# Bài 4.8 · Dữ liệu khi tách microservice

1. A–B · Quyền sở hữu và đọc dữ liệu nhiều dịch vụ (10 phút).
2. C–E · Giao dịch, Saga, nhất quán sau một khoảng trễ và outbox (25 phút).
3. F–G · Replica, sự cố và quyết định kiến trúc (10 phút).

Đề xuất theo dõi một task từ lúc chuyển sang done đến khi người dùng thấy thông báo. Tùy chọn đọc [lab.sql](lab.sql) và [kết quả](results.txt).

## A · Ai được ghi?

Task Service sở hữu cả cha, con và các sự kiện cần phát. Nếu Notification Service tự sửa status, nó có thể bỏ qua kiểm tra con chưa hoàn thành. Vì vậy chỉ Task Service ghi dữ liệu task. Notification Service sở hữu nội dung và trạng thái đã đọc của thông báo. Khi tách process, nên cấp role riêng và giới hạn quyền theo schema. Một PostgreSQL dùng chung tiết kiệm chi phí nhưng vẫn chung tài nguyên và phạm vi sự cố.

## B · Ai ghép dữ liệu?

Trong Task Service, JOIN cha với con là hợp lý. Để hiển thị tên người tạo, BFF có thể lấy danh sách task, gom owner_id duy nhất rồi gọi API hồ sơ theo lô. Tránh mỗi task gọi một lần. Nếu API hồ sơ chậm, có thể hiển thị tên tạm khi chính sách sản phẩm cho phép. Vẫn phải kiểm tra quyền đọc task tại Go. JOIN trực tiếp bảng do service khác quản lý khiến thay đổi schema của một bên có thể phá bên còn lại.

## C · Khi nào cần Saga?

COMMIT của Task Service không bảo đảm một HTTP request tới hệ thống khác thành công. Giữ khóa database trong lúc gọi mạng làm tăng thời gian chờ và vẫn có thể mất phản hồi sau khi bên kia đã ghi dữ liệu.

Saga chia quy trình thành các giao dịch cục bộ. Ví dụ giả định khi đặt thiết bị lab, dịch vụ kho giữ router, dịch vụ lịch đặt giờ. Nếu lịch từ chối dứt khoát, gửi lệnh trả router theo mã đặt chỗ. Đây là một giao dịch bù mới, có thể cần retry. Khi chỉ bị timeout, kiểm tra trạng thái theo mã đặt chỗ trước khi quyết định bù. Có thể dùng một bộ điều phối theo dõi các bước hoặc cho các service phản ứng với sự kiện. Cần lưu tiến độ, chống xử lý trùng và cảnh báo khi bù thất bại.

Trong dự án hiện tại, lỗi thông báo không làm mất giá trị của việc hoàn thành task. Giữ cha và con trong một giao dịch PostgreSQL. Theo ADR 005, nếu không ghi được sự kiện outbox thì hủy cả thay đổi task. Nếu đã commit cả hai mà gửi thông báo lỗi thì giữ task done và thử gửi lại.

## D · Eventual consistency

Task đã done có thể xuất hiện trước thông báo. Hai màn hình phản ánh hai thời điểm xử lý khác nhau. Hệ thống chỉ bắt kịp nếu worker tiếp tục chạy và sự cố được xử lý. Theo dõi số sự kiện chờ, tuổi sự kiện cũ nhất, số lần thử và lỗi cuối. Giới hạn tốc độ retry, tăng dần khoảng chờ và tách sự kiện lỗi kéo dài để xử lý thủ công. Khi phục hồi, so tốc độ gửi thành công với tốc độ phát sinh sự kiện mới.

## E · Thử mất xác nhận

Chạy từ gốc dự án trong một phiên psql riêng.

```bash
psql -X -d personal_task_lab -f exercises/phase-04/lesson-08/lab.sql
```

Script dùng bảng tạm trong một phiên PostgreSQL, với các lần commit riêng cho phía gửi và nhận. Mô phỏng gián đoạn bằng cách trì hoãn nhận hoặc bỏ qua bước đánh dấu đã giao. Kết thúc phiên, bảng tạm tự mất. Không có worker thật, sự cố mạng thật hay migration mới.

| Bước đã chạy | Trạng thái | Outbox chờ xác nhận | Thông báo đã lưu |
|---|---|---:|---:|
| Rollback transaction hoàn thành | todo | 0 | 0 |
| Hoàn thành rồi lặp lại cùng lệnh khi đã done | done | 1 | 0 |
| Bên nhận commit, mất xác nhận | done | 1 | 1 |
| Gửi lại cùng event_id và nhận xác nhận | done | 0 | 1 |
| Mở lại rồi hoàn thành lần nữa | done | 0 | 2 |

- UPDATE chỉ đổi dòng chưa done. RETURNING cung cấp dòng vừa đổi để INSERT sự kiện trong cùng giao dịch.
- Phía nhận dùng khóa chính event_id và ON CONFLICT DO NOTHING. Chỉ xác nhận sau khi ghi thành công. Khi nhiều nguồn phát sự kiện, cần ID duy nhất toàn cục hoặc khóa ghép gồm nguồn và ID.
- Một sự kiện được giao nhiều lần nhưng chỉ tạo một thông báo trong bảng. Không suy rộng thành gửi email hay push đúng một lần. Với nhiều người nhận, khóa có thể cần thêm recipient_id.
- Idempotency-Key nhận diện một ý định của client khi retry API. event_id nhận diện một sự kiện đã sinh. task_id nhận diện đối tượng và có thể xuất hiện trong nhiều sự kiện.

## F · Replica và điểm lỗi chung

Read replica bất đồng bộ phục vụ một phần lưu lượng đọc nhưng có thể trễ. Sau khi PATCH thành công, đọc ngay từ primary nếu giao diện phải hiển thị trạng thái mới. Dashboard chấp nhận trễ có thể dùng replica khi số liệu tải chứng minh cần thiết. Replica không tự giải quyết giới hạn ghi. Theo dõi replication lag, lỗi kết nối và thử chuyển đổi dự phòng. Cần backup riêng vì xóa nhầm cũng có thể lan sang replica.

## G · Chốt phạm vi hiện tại

Theo [ADR 004–005](../../../docs/decisions/README.md), giữ một Go backend với ranh giới module rõ ràng. PostgreSQL local đã chạy thật. Khi tách thông báo, ưu tiên outbox và xử lý lặp an toàn. Hoãn tách database vật lý, replica, Saga và broker đến khi có nhu cầu cụ thể. Kiểm chứng lại bằng cách dừng receiver, gửi trùng và khởi động lại worker khi có triển khai thật.

## Hỏi đáp

**Khi outbox còn pending, người dùng đã nhận thông báo chưa?** Có thể đã nhận. Lab cho thấy mất xác nhận khiến trạng thái phía gửi chưa phản ánh việc phía nhận đã commit. Đối chiếu event_id ở cả hai bên trước khi xử lý thủ công.

### Tổng kết thảo luận cuối giai đoạn

1. **Thông báo bị gián đoạn 30 phút.** Tiếp tục nhận hoàn thành task khi ghi được cả trạng thái và outbox. Người học đề xuất xem xét giá trị của thông báo tại thời điểm gửi. Ví dụ, nếu task đã mở lại, có thể bỏ nhắc hoàn thành dưới dạng thông báo tức thời và giữ sự kiện lịch sử. Đây là đề xuất cần chốt theo loại thông báo. Phân biệt đã gửi với bỏ qua có lý do. Khi phục hồi, giới hạn tốc độ, theo dõi tuổi sự kiện cũ nhất, tốc độ phát sinh và xử lý, lỗi, tài nguyên và p95 của API chính. Nếu còn 10.000 sự kiện, xử lý 100 mỗi giây và có thêm 20 mỗi giây thì dự kiến hết tồn sau 125 giây ở tốc độ ổn định.
2. **Dashboard trễ 3 giây.** Người học nghi ngờ replication lag. Đối chiếu cùng task ID tại primary, replica và phản hồi API. Nếu replica trễ, kiểm tra tốc độ ghi, truyền và áp dụng WAL. Nếu hai nguồn đã đồng bộ, kiểm tra cache hoặc chu kỳ làm mới UI. Đề xuất đọc primary cho thao tác vừa ghi khi cần hiển thị ngay.
3. **Duyệt một phần kiến trúc.** Người học ưu tiên khả năng mở rộng và tính thiết thực. Đề xuất giữ module và quyền sở hữu rõ ràng, đo tải trước khi tăng hạ tầng. Chưa phê duyệt triển khai dịch vụ mới. Cần chỉ ra vấn đề, số đo, chi phí vận hành và phương án quay lui cho từng thay đổi.
