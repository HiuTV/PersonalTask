# Bài 2 · Kiến trúc Go và xử lý xung đột

1. Theo dấu một PATCH bị từ chối (3 phút).
2. Tìm đúng nơi sửa trong source code (3 phút).
3. Giữ đúng quy tắc khi hai request đến cùng lúc (4 phút).

Lộ trình cốt lõi 1 → 2 → 3. Phần chuyển sang PostgreSQL để sau. Đây là thiết kế cho [hợp đồng Bài 1](../lesson-01/README.md), đã triển khai phần CRUD ở Bài 3.

## 1. Theo dấu PATCH /api/tasks/42

Giả sử 42 là cha, 43 là con chưa xong. Người dùng đặt status của 42 thành done.

- Middleware gắn request ID. Router chọn handler theo method và path.
- Handler kiểm tra ID, JSON và giá trị status. Nếu status không hợp lệ thì trả 400.
- Service kiểm tra quy tắc B2 trên trạng thái hiện tại. Có con chưa xong thì từ chối, không ghi thay đổi.
- Handler ánh xạ lỗi nghiệp vụ thành 409 incomplete_subtasks. Log đề xuất gồm request_id, task_id, status và reason. Không cần log nội dung task.

Nếu UI báo lỗi, tìm request ID và reason trước. 409 đúng quy tắc là hành vi dự kiến. Nếu 43 đã hoàn thành, kiểm tra còn con nào khác chưa xong, có lọc thùng rác và thứ tự xử lý hai request.

## 2. Cấu trúc dự kiến trong một tiến trình

| Đường dẫn dự kiến | Chịu trách nhiệm |
|---|---|
| backend/cmd/api/main.go | Khởi tạo store, service, HTTP server |
| backend/internal/httpapi/ | Route, log, đọc JSON, ánh xạ lỗi sang HTTP |
| backend/internal/task/ | Task, quy tắc B2, nghiệp vụ, hợp đồng lưu trữ |
| backend/internal/memory/ | Lưu RAM, đồng bộ đọc và ghi |

Tương tự web quản trị router, HTTP tiếp nhận lệnh, logic quản lý quyết định có thể áp dụng cấu hình, tầng lưu trữ ghi trạng thái. Các tầng gọi hàm trong cùng tiến trình. Chỉ dùng dữ liệu mẫu tại 127.0.0.1:8080.

## 3. Vì sao phải kiểm tra và cập nhật cùng nhau?

A thấy cha không còn con nên chuẩn bị xóa. B thấy cha còn tồn tại nên chuẩn bị tạo con. Nếu cả hai cùng ghi, con có thể trỏ tới cha trong thùng rác.

Đề xuất store cung cấp thao tác cập nhật có khóa bao trùm cả đọc, kiểm tra nghiệp vụ và ghi. Service cung cấp quy tắc. Chuẩn bị thay đổi rồi chỉ ghi khi hợp lệ. Không giữ khóa khi gửi HTTP. Một khóa chung đơn giản nhưng có thể làm các thao tác độc lập chờ nhau. Đo thời gian chờ trước khi tăng độ phức tạp.

**Kế hoạch kiểm thử**. Nếu A thắng, B không thể tạo con. Nếu B thắng, A nhận 409 active_subtasks. Kiểm tra cả hai thứ tự và trạng thái cuối. Khi có nhiều tiến trình, khóa Go chỉ bảo vệ một tiến trình. Sang PostgreSQL cần cơ chế giao dịch và khóa phù hợp.

**Quyết định B**. Mở lại con tự chuyển cha đã done về in_progress trong cùng lần cập nhật. Xem [Bài 3](../lesson-03/README.md).
