# Bài 5.7 · Taskflow kết nối PostgreSQL

1. Mở trang và theo dấu một lần ghi (6 phút).
2. Kiểm tra phân trang, tìm kiếm và tiến độ toàn bộ (6 phút).
3. Xử lý lỗi và nghiệm thu sau reload (8 phút).

## A · Chạy local

Từ thư mục backend chạy `go run ./cmd/api` nếu cổng 8080 chưa có ứng dụng. Mở [Taskflow](http://127.0.0.1:8080/) trên laptop. [Hướng dẫn chuẩn bị PostgreSQL](../../../backend/README.md). Chỉ lưu nội dung thử nghiệm. Chưa có xác thực, mọi client dùng chung local-demo.

[main.go](../../../backend/cmd/api/main.go) dùng go:embed đóng gói UI với binary. Sửa file UI cần build và chạy lại. Cùng origin giúp gọi API bằng đường dẫn tương đối. Static dùng no-cache, API dùng no-store. Giai đoạn 6 sẽ học Next.js và NestJS BFF. Chưa đổi DNS hay mở truy cập LAN.

## B · Theo dấu bằng Network

[HTML](../../../backend/cmd/api/ui/index.html) và [CSS](../../../backend/cmd/api/ui/style.css) kế thừa mẫu Bài 5.2. [app.js](../../../backend/cmd/api/ui/app.js) đọc lệnh từ UI, gọi fetch và hiển thị dữ liệu do server xác nhận.

| Thao tác | HTTP | Kiểm tra |
|---|---|---|
| Mở hoặc tải lại | GET /api/tasks và GET /api/dashboard/summary | Trang hiện tại cùng tổng số theo từng trạng thái |
| Thêm | POST /api/tasks | 201, quay về trang đầu và sắp mới nhất trước |
| Đổi tên, ưu tiên hoặc trạng thái | PATCH /api/tasks/{id} | 200, đọc lại danh sách và tiến độ |
| Xóa mềm | DELETE /api/tasks/{id} | 204 nên không đọc JSON, xem lại với trash=true |
| Khôi phục | POST /api/tasks/{id}/restore | 200, task rời thùng rác |

Lưu thành công rồi tải lại bằng GET giúp thấy cả thay đổi của task cha do nghiệp vụ. Nếu GET sau ghi lỗi, UI phân biệt đã lưu nhưng chưa tải lại với chưa xác nhận ghi. Chưa có Idempotency-Key nên tránh tự retry POST bị timeout.

## C · State và hiệu năng

- Tìm theo tên dùng debounce 300 ms. Hủy lượt đọc cũ ngay khi thay đổi input. Kiểm tra tín hiệu hủy trước khi render để kết quả cũ không ghi đè.
- PostgreSQL lọc, sắp xếp và phân trang 20 dòng. [Summary](../../../backend/internal/postgres/store.go) dùng COUNT với FILTER trong một câu SQL theo owner và loại deleted_at. Đếm cả task cha lẫn con. Mỗi lần đọc hiện gửi cả hai GET song song. Hai request có thể thấy hai snapshot khác nhau nếu người khác vừa ghi. Có thể tách việc làm mới summary khỏi thao tác tìm kiếm khi đo được chi phí.
- UI chờ server xác nhận thay đổi. Trong lúc ghi, khóa điều khiển để tránh nhấn lặp. Nếu cha còn con chưa hoàn thành, hiển thị lỗi 409 với request ID và giữ checkbox cũ.
- Chưa có form sửa mô tả, tag, deadline và quan hệ cha con. PATCH chỉ gửi trường cần sửa. Các tính năng API đó vẫn dùng được bên ngoài UI.

## D · Nghiệm thu

Chrome headless Windows chạy bản sao UI gắn mã kiểm thử, gọi Go và cụm PostgreSQL tạm. Đã tạo task, đổi tên WAN 2, đánh dấu xong, xóa mềm, khôi phục và mở lại trang thấy WAN 2 vẫn done. Đã tạo cha và con qua API, bấm hoàn thành cha trên UI, nhận 409 và checkbox chưa được đánh dấu. Với 21 task có 1 done, hai trang có 20 và 1 dòng, tiến độ làm tròn 5%. Tìm WAN trả đúng dòng. Không đưa dữ liệu thử vào personal_task_dev.

[Kiểm thử tích hợp](../../../backend/tests/integration.py) chạy lại bằng python3 tests/integration.py từ backend. Bao gồm HTML, cache headers, summary theo chủ sở hữu và loại trừ thùng rác. Bộ test này chạy HTTP trực tiếp, khác lần kiểm thử Chrome riêng. Vet, build và go test -race đã qua.

## Hỏi đáp

**Vì sao bấm hoàn thành rồi task biến mất?** Nếu đang lọc Cần làm, dòng đã chuyển sang Đã xong nên không còn khớp. Kiểm tra Tất cả và response GET trước khi kết luận mất dữ liệu.

**Nếu danh sách rỗng và nếu database lỗi thì khác nhau thế nào?** Thành công với total bằng 0 hiển thị lời mời tạo task. Lỗi hiển thị cảnh báo và cho phép tải lại. Khi đọc lỗi, số liệu cũ nếu có chưa được xác nhận lại.

### Thảo luận cuối bài

1. Debounce 300 ms đã có. Mỗi lượt tìm vẫn gọi cả danh sách và summary. Đề xuất chỉ tải danh sách khi đổi từ khóa, bộ lọc, sắp xếp hoặc trang. Làm mới summary khi mở trang, tạo, xóa, khôi phục, đổi trạng thái và khi cần đồng bộ thay đổi từ nơi khác. Đã áp dụng và đo lại ở [Bài 5.8](../lesson-08/README.md).
2. Đo riêng PATCH, hai GET chạy song song và thời gian render trước khi đổi chiến lược UI. Promise.all chờ cả hai GET thành công, nên summary chậm có thể làm chậm hiển thị dù PATCH nhanh.
3. Optimistic và pessimistic mô tả lúc UI hiển thị thay đổi. Persistence mô tả việc lưu dữ liệu bền vững. Trong Taskflow, PATCH trả 200 sau khi transaction commit thành công. Hai GET trả 503 sau đó không hoàn tác thao tác ghi. UI đã có thông báo “Đã lưu nhưng chưa tải lại được”. Nút Tải lại chỉ gọi GET.
