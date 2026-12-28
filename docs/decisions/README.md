# Quyết định đã thống nhất

| ADR | Quyết định và lý do | Đánh đổi và điểm xem xét lại |
|---|---|---|
| 001 | Next.js dựng UI. NestJS làm BFF tổng hợp dữ liệu cho màn hình và định tuyến đến Go. Go giữ quy tắc nghiệp vụ và quyền sở hữu. | Thêm một chặng mạng. Đo độ trễ và tránh lặp logic giữa Next.js, NestJS và Go. |
| 002 | Học SQL trên PostgreSQL local rồi dùng Supabase PostgreSQL. Chỉ backend Go truy cập DB. | Trước khi chuyển cần kiểm tra migration, TLS, giới hạn kết nối, quyền và chi phí. |
| 003 | Thử xác thực Go với tài khoản giả ở local để hiểu session. Production dùng Firebase Auth. Go xác minh ID token bằng Firebase Admin SDK và lấy UID từ token đã xác minh. | Hai cách xác thực cần kiểm thử riêng. Loại bỏ đường đăng nhập thử nghiệm khỏi bản triển khai. |
| 004 | Đích là microservices triển khai độc lập. Task Service sở hữu cả cha và con để cập nhật nhất quán. Ban đầu các module nghiệp vụ cùng chạy trong một tiến trình Go. Tách dần thành microservices sau khi hiểu ranh giới dữ liệu. | Khi tách cần xử lý timeout, lỗi mạng và tính nhất quán. Đánh giá nhu cầu triển khai độc lập của từng module. |
| 005 | Khi task chuyển sang done, lưu sự kiện để gửi thông báo bất đồng bộ. Task Service có thể trả thành công khi đã lưu bền trạng thái và sự kiện, kể cả khi Notification Service ngừng hoạt động. | Dự kiến dùng transactional outbox khi có PostgreSQL. Chấp nhận thông báo trễ, cần chống trùng theo event_id và theo dõi sự kiện chờ lâu. Chưa triển khai ở bản RAM. |
| 006 | Chọn B cho hiutinmin.space. Reverse proxy phục vụ cùng origin HTTPS, chuyển /api và /api/* đến NestJS BFF, các đường dẫn còn lại đến Next.js. Browser gọi đường dẫn tương đối. | Cần kiểm tra định tuyến và giữ nguyên method, path, thông tin xác thực. Go vẫn kiểm tra token và quyền sở hữu. Chỉ cấu hình CORS cho luồng khác origin khi cần. Chưa thay đổi hạ tầng. |
