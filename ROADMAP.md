# Lộ trình

| Giai đoạn | Sản phẩm hoặc cách kiểm chứng |
|---|---|
| 0 | Kiểm tra công cụ WSL2 khi cần dùng |
| 1 | Dùng Go net/http, curl và DevTools để theo dấu HTTP, sau đó tìm hiểu DNS và TLS |
| 2 | Đọc luồng xử lý Go, khoanh vùng sự cố và kiểm chứng tối ưu qua ba tình huống |
| 3 | Xây API CRUD cho task trong bộ nhớ |
| 4 | PostgreSQL local, SQL, transaction, index, migration và pgx. Kiểm tra dữ liệu sau restart |
| 5 | Dùng HTML, CSS, JS và TypeScript gọi API, quan sát CORS |
| 6 | Next.js và NestJS BFF. Theo dấu request từ UI qua BFF đến Go |
| 7 | Thử session bằng Go ở local rồi tích hợp Firebase Auth. Kiểm thử cách ly hai tài khoản |
| 8 | Tổ chức module user và task trong một backend Go, kiểm thử ranh giới module |
| 9 | Docker Compose, tách service và quan sát khi một service ngừng chạy |
| 10 | Supabase PostgreSQL, Cloud Run, IAM, Cloudflare DNS và HTTPS sau khi duyệt chi phí |
| 11 | CI/CD, log, tracing, cảnh báo và diễn tập rollback |

Mỗi bài cần có dự đoán, kết quả thực tế, giải thích của người học và xác nhận trước khi chuyển bài.

## Go cho vận hành

Giai đoạn 2 dự kiến 30 phút. AI viết code, chạy thử và đưa số liệu. Người học đọc sơ đồ, dự đoán hành vi và quyết định dựa trên bằng chứng. Cú pháp Go là phần tra cứu khi cần.

| Bài | Tình huống | Bằng chứng cần xem | Quyết định |
|---|---|---|---|
| 1 · 8 phút | Request qua handler → service → nơi lưu task. Struct mô tả dữ liệu, interface xác định cách gọi | Đối chiếu log cùng request ID với status và lỗi từng tầng | Khi nào sửa route, khi nào điều tra nơi lưu dữ liệu? |
| 2 · 10 phút | Phụ thuộc phản hồi chậm. Quan sát context, timeout, hủy và giới hạn xử lý đồng thời | Độ trễ p95, tỷ lệ lỗi và số goroutine trước, trong và sau khi gây chậm | Tăng timeout hay giới hạn tải? Đánh đổi giữa thời gian chờ và tài nguyên là gì? |
| 3 · 12 phút | AI đề xuất một thay đổi hiệu năng | Chạy test chức năng và đo cùng tải trước/sau. So p95, thông lượng, CPU, RAM và lỗi | Giữ thay đổi hay hoàn tác? Đặt tiêu chí chấp nhận và cách quay lui trước khi thử |

Khi AI cần người quản lý quyết định, trình bày vấn đề, dữ liệu quan sát, phương án, rủi ro, chi phí, khuyến nghị và cách kiểm chứng. Nếu thiếu bằng chứng, ghi rõ điều cần đo. Áp dụng cách học này cho các giai đoạn sau.
