# Bài 4.7 · Đưa Task Service lên PostgreSQL local

A–B xem migration và schema (10 phút), C–E theo dấu một request (15 phút), F–G nghiệm thu và thảo luận vận hành (15 phút). Tùy chọn đọc code ở từng liên kết.

## A · Version database

Git lưu code. Một database đang chạy có dữ liệu và cấu trúc riêng. Nếu code mới truy vấn cột chưa tồn tại, API có thể lỗi ngay lần đầu sử dụng. [Migration 001](../../../backend/migrations/001_tasks.sql) là bước khởi tạo có thứ tự để môi trường mới tạo được cùng cấu trúc.

Trong backend, chạy trên database dev đã tạo bằng lệnh dưới. psql thực thi cả lệnh SQL và điều kiện kiểm tra phiên bản.

```bash
psql -X -d personal_task_dev -f migrations/001_tasks.sql
psql -X -d personal_task_dev -c 'TABLE task.schema_migrations'
```

BEGIN và COMMIT gom thay đổi schema và ghi nhận version trong cùng giao dịch. Khóa advisory chỉ cho một tiến trình chạy phần migration tại một thời điểm khi cùng dùng khóa này. Lần đầu thêm version 1. Lần hai thấy version 1 nên bỏ qua. Nếu lỗi trước commit, psql dừng và kết nối đóng sẽ hủy giao dịch.

Giữ nguyên file đã áp dụng và viết 002 cho thay đổi tiếp theo. Nếu bản phát hành mới có lỗi sau commit, dừng ghi khi cần, dùng bản ứng dụng tương thích hoặc migration sửa lỗi đã thử. Quay lại binary dùng RAM sẽ khiến người dùng không thấy dữ liệu PostgreSQL. Không có lệnh tự động xóa bảng dev. Trước thay đổi có nguy cơ mất dữ liệu, cần backup và thử khôi phục.

## B · Schema

task.tasks lưu ID tự sinh, owner_id, nội dung, ưu tiên, trạng thái, hạn, tags, cha và thời điểm tạo, sửa, xóa mềm. Khóa ngoại (owner_id,parent_id) yêu cầu cha tồn tại và cùng chủ. Go kiểm tra thêm giới hạn một cấp và trạng thái xóa.

Bài 4.2 thử bảng task_tags với khóa duy nhất theo cặp. Bản này dùng text[] để giữ thứ tự và tag trùng của API, giới hạn 20 phần tử. Lọc tag phải duyệt mảng. Nếu cần thống kê theo tag lớn, đo lại trước khi đổi thiết kế. tasks_children phục vụ kiểm tra con còn hoạt động. tasks_feed nhắm đến màn hình mặc định sắp theo thời gian và ID, không bắt buộc lọc trạng thái. Chưa benchmark schema này ở một triệu dòng.

## C–E · Theo dấu request

1. [main.go](../../../backend/cmd/api/main.go) đọc cấu hình, tạo một pgxpool và kiểm tra version 1 trước khi listen. [Cách chạy](../../../backend/README.md) dùng Unix socket local. Mặc định tối đa 4 kết nối mỗi process và 2 giây cho toàn bộ thao tác store gồm chờ pool, khóa và SQL. Đây là giá trị khởi đầu.
2. [handler.go](../../../backend/internal/httpapi/handler.go) kiểm tra HTTP và chuyển context của request xuống Go. Owner cố định local-demo. Không lấy danh tính từ header. Chưa có đăng nhập nên chỉ dùng dữ liệu mẫu trên loopback.
3. [service.go](../../../backend/internal/task/service.go) giữ quy tắc nghiệp vụ dùng chung với RAM. PATCH cùng hạn ở múi giờ khác được chuẩn hóa UTC đến microsecond trước khi so sánh. PostgreSQL không lưu ký tự NUL trong text nên API từ chối ký tự này.
4. [store.go](../../../backend/internal/postgres/store.go) chạy ghi trong Read Committed. Với task hiện có, khóa dòng gốc trước rồi đọc lại task. Khi tạo con, khóa cha trước khi kiểm tra. Mọi thao tác ghi của ứng dụng lên cùng gia đình task cùng tuân thủ giao thức. Khi mở lại con của cha đã done, ghi cha về in_progress và lưu con trong cùng transaction. Nếu bước sau lỗi, rollback cả hai.
5. Xóa cha kiểm tra con bằng EXISTS. Đọc danh sách dùng Repeatable Read chỉ đọc để total và trang dữ liệu thấy cùng snapshot trong một request. Điều kiện lọc dùng tham số, trường sort được chọn từ danh sách cố định. Hai HTTP request phân trang vẫn có thể thấy hai snapshot khác nhau. Kết thúc giao dịch đọc bằng rollback để trả kết nối.

## F · Kiểm chứng

Chạy từ backend, cần Go, Python 3 và PostgreSQL local có pg_config, initdb, pg_ctl, psql. Dùng tài khoản Linux thường.

```bash
go vet ./...
go build ./...
go test -race -count=1 ./...
python3 tests/integration.py
```

Vet, build và test Go với Race Detector đã qua. [Test tích hợp](../../../backend/tests/integration.py) build binary riêng, tạo cluster tạm chỉ nghe Unix socket, chạy hai tiến trình API trên cổng loopback tạm rồi dọn dẹp. Kết quả lượt cuối như sau.

| Tình huống | Kết quả |
|---|---|
| Migration hai lần | Một dòng version 1 |
| Tạo task, dừng Go rồi mở hai instance | Cùng đọc đúng task và hạn UTC |
| Giả header Bob, đọc và sửa dữ liệu của Bob | Vẫn là local-demo, trả 404 với task của Bob |
| Lọc tiếng Việt, tag, phân trang, xóa mềm và khôi phục | Qua kiểm tra |
| Ép lỗi CHECK khi tạo con sau khi mở lại cha | HTTP 500, cha vẫn done, không lưu con |
| 50 lượt xóa cha đồng thời tạo con | 33 lượt xóa thành công và tạo bị từ chối, 17 lượt tạo thành công và xóa bị từ chối. Không còn con hoạt động dưới cha đã xóa |
| Giữ khóa lâu hơn hạn chờ | PATCH trả 503, tiêu đề không đổi sau khi nhả khóa |
| Dừng cluster thử và khởi động lại | Hai API trả 503 rồi đọc lại thành công mà không restart Go |

Số lượt theo từng thứ tự phụ thuộc lịch chạy. Điều cần giữ là mỗi lượt chỉ một thao tác thành công. Database personal_task_dev vẫn sạch với 0 task sau test. Không dừng cluster chính.

## G · Hỏi đáp vận hành

**GET /api/health trả 200 có bảo đảm database hoạt động?** Endpoint hiện chỉ báo process còn trả lời. Khi chẩn đoán, kiểm tra thêm GET /api/tasks, mã lỗi và request ID. Lúc startup thiếu migration hoặc không kết nối được thì API dừng. Khi đang chạy và database mất kết nối thì API có thể trả 503.

**Có nên tự động gửi lại POST khi nhận timeout?** Có thể database đã commit trước khi client mất phản hồi. Hợp đồng hiện cho phép trùng tên và chưa có idempotency key. Cần cơ chế chống trùng trước khi retry mù.

**Đã sẵn sàng production chưa?** Chưa. Còn xác thực, kiểm thử tải và cấu hình triển khai. Bộ nhớ RAM chỉ là adapter cho test và benchmark cũ. Chưa triển khai outbox.

### Thảo luận cuối bài

1. Giữ nguyên 001. Database đã có version 1 sẽ bỏ qua phần sửa bên trong điều kiện pending. Tạo 002 để thêm reminder_at cho cả môi trường cũ và mới.
2. Giữ /api/health cho liveness. Đề xuất /api/ready kiểm tra truy cập PostgreSQL với timeout ngắn. Khi mọi instance phụ thuộc cùng database, kiểm tra readiness có thể loại toàn bộ instance khỏi luồng nhận request. Cần cảnh báo riêng cho database. Xem [Cloud Run health checks](https://docs.cloud.google.com/run/docs/configuring/healthchecks).
3. Dùng cùng Idempotency-Key khi retry một lần tạo task. Đề xuất khóa duy nhất theo owner, thao tác và key. Ghi nhận key và kết quả cùng transaction với task. Cùng key và nội dung trả lại kết quả đã lưu, cùng key khác nội dung thì từ chối. Chưa triển khai readiness hoặc idempotency.
