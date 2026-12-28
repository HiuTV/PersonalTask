# Tổng kết Giai đoạn 4 · PostgreSQL

| Bài | Điều cần nhớ khi review hệ thống |
|---|---|
| [1 · Persistence](lesson-01/README.md) | Restart không thay thế việc thử khôi phục backup. |
| [2 · Schema](lesson-02/README.md) | Foreign key kiểm tra quan hệ, Go vẫn phải kiểm tra độ sâu và xóa mềm. |
| [3 · SQL](lesson-03/README.md) | Đếm đúng task sau JOIN, kiểm tra chủ sở hữu và phạm vi UPDATE. |
| [4 · Transaction](lesson-04/README.md) | Các instance cùng khóa cha trước khi kiểm tra và ghi. |
| [5 · Index](lesson-05/README.md) | So sánh thời gian đọc, ghi, dung lượng và tính đúng trên cùng dữ liệu. |
| [6 · Pool](lesson-06/README.md) | Tách thời gian chờ kết nối khỏi SQL và tính ngân sách cho mọi instance. |
| [7 · Tích hợp](lesson-07/README.md) | Migration 001 và pgxpool chạy thật. Đã thử hai instance, restart, rollback, lock timeout và DB ngừng hoạt động. |
| [8 · Microservices](lesson-08/README.md) | Đã mô phỏng mất xác nhận và chống trùng bằng SQL. Chưa có dịch vụ thông báo thật. |

[Hướng dẫn backend](../../backend/README.md) · Database dev dùng owner local-demo, chưa có xác thực. Kết quả benchmark là số đo local. Giai đoạn 5 sẽ theo dấu request từ trình duyệt qua HTTP và CORS sau khi người học xác nhận.

Đã hoàn thành thảo luận cuối giai đoạn về giá trị của thông báo gửi muộn, xác minh độ trễ replica và tiêu chí duyệt mở rộng trong [hỏi đáp Bài 4.8](lesson-08/README.md#tổng-kết-thảo-luận-cuối-giai-đoạn).
