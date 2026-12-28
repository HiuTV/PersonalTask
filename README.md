# Quản lý công việc cá nhân

Mục tiêu là giải thích được hành trình của một thao tác từ trình duyệt đến dữ liệu lưu trên đĩa và ngược lại.

AI viết và kiểm thử mã nguồn. Người học tập trung vào vận hành, tìm điểm nghẽn và đánh giá các quyết định kỹ thuật qua số liệu. [Giai đoạn 2 rút gọn](ROADMAP.md#go-cho-vận-hành) dùng ba tình huống thực tế.

## Kiến trúc đích · Microservices

[Task Service](backend/README.md) chạy local bằng Go, sở hữu task cha và con. Giai đoạn 8–9 tách các dịch vụ theo nghiệp vụ để triển khai độc lập và thử lỗi mạng. Thông báo là ứng viên tách riêng.

Trình duyệt → Next.js (UI) → NestJS (BFF/API Gateway) → Go (nghiệp vụ) → PostgreSQL.

Mũi tên biểu diễn trách nhiệm. Khi trang đã tải, trình duyệt cũng có thể gọi trực tiếp NestJS. Ví dụ khi đổi trạng thái task, NestJS chuyển yêu cầu và thông tin xác thực, Go kiểm tra danh tính, quyền sở hữu và cập nhật bản ghi. UI hiển thị kết quả sau khi nhận phản hồi.

Xem [quyết định kiến trúc](docs/decisions/README.md), [lộ trình](ROADMAP.md) và [tiến độ](PROGRESS.md).

## Tài nguyên dự án

- GitHub [HiuTV/PersonalTask](https://github.com/HiuTV/PersonalTask)
- Tên miền Cloudflare `hiutinmin.space`

## Giai đoạn 4 – Bài 8

[Database trong microservices](exercises/phase-04/lesson-08/README.md) · [Tổng kết tám bài PostgreSQL](exercises/phase-04/README.md).

## Giai đoạn 4 – Bài 7

[Migration và tích hợp PostgreSQL vào Go](exercises/phase-04/lesson-07/README.md) · Task Service lưu bền vững trên PostgreSQL local. [Hướng dẫn chạy](backend/README.md).

## Giai đoạn 4 – Bài 6

[Connection Pool](exercises/phase-04/lesson-06/README.md) · 100 yêu cầu đồng thời, timeout và ngân sách kết nối.

## Giai đoạn 4 – Bài 5

[Index và EXPLAIN ANALYZE](exercises/phase-04/lesson-05/README.md) · So sánh chi phí đọc, ghi và dung lượng trên 1 triệu task.

## Giai đoạn 4 – Bài 4

[Transaction, ACID và khóa dòng](exercises/phase-04/lesson-04/README.md) · Hai phiên PostgreSQL cùng xóa cha và tạo con.

## Giai đoạn 4 – Bài 3

[SQL, CRUD và kiểm tra số liệu dashboard](exercises/phase-04/lesson-03/README.md) · Thử JOIN với task nhiều tag và task chưa có tag.

## Giai đoạn 4 – Bài 2

[Thiết kế bảng task và thử ràng buộc PostgreSQL](exercises/phase-04/lesson-02/README.md) · Phân biệt quy tắc database và nghiệp vụ.

## Giai đoạn 4 – Bài 1

[Thử khởi động lại Go và PostgreSQL](exercises/phase-04/lesson-01/README.md) · Hai kho dữ liệu độc lập.

## [Tổng kết Giai đoạn 3 · Task Service trong RAM](exercises/phase-03/README.md)

## Giai đoạn 3 – Bài 5

[Lọc, tìm kiếm, sắp xếp và phân trang](exercises/phase-03/lesson-05/README.md) · Đo chi phí trả 20 dòng từ 100.000 task.

## Giai đoạn 3 – Bài 4

[Validation, lỗi và log](exercises/phase-03/lesson-04/README.md) · Đã tổng kết.

## Giai đoạn 3 – Bài 3

[Task CRUD trên loopback](exercises/phase-03/lesson-03/README.md) · Đã chốt hướng thông báo bất đồng bộ theo ADR 005.

## Giai đoạn 3 – Bài 2

[Kiến trúc Go và xử lý xung đột](exercises/phase-03/lesson-02/README.md) · Đã chọn tự mở lại cha.

## Giai đoạn 3 – Bài 1

[Yêu cầu và hợp đồng Task API](exercises/phase-03/lesson-01/README.md) · Đã chốt phạm vi và quy tắc B2.

## Giai đoạn 2 – Bài 3

[Đánh giá tối ưu bằng benchmark và CPU profile](exercises/phase-02/lesson-03/README.md) · Đã tổng kết.

## Giai đoạn 2 – Bài 2

[API chậm, timeout và giới hạn tải](exercises/phase-02/lesson-02/README.md) · Đã tổng kết.

## Giai đoạn 2 – Bài 1

[Cùng 404, sửa ở đâu?](exercises/phase-02/lesson-01/README.md) · Đã tổng kết.

## Giai đoạn 1 – Bài 4

[Theo dấu request và khoanh vùng lỗi](exercises/phase-01/lesson-04/README.md) · Đã tổng kết. Còn thực hành DevTools trên laptop.

## Giai đoạn 1 – Bài 3

[HTTPS, TLS và chứng chỉ](exercises/phase-01/lesson-03/README.md) · Đã tổng kết.

## Giai đoạn 1 – Bài 2

[DNS, tên miền và Cloudflare](exercises/phase-01/lesson-02/README.md) · Đã tổng kết.

## Giai đoạn 1 – Bài 1

Hãy hình dung trang trạng thái của router. Trình duyệt tải HTML, sau đó người dùng bấm liên kết để lấy JSON. Mỗi thao tác tạo một HTTP request riêng. Cả hai có thể dùng chung kết nối TCP.

Trong Go, net/http đảm nhiệm lắng nghe socket, nhận kết nối và phân tích HTTP. Handler tương tự callback trong C. Nó đọc r.Method và r.URL.Path từ *http.Request, rồi ghi header, status và body qua http.ResponseWriter.

[Bài giảng, giải thích code và hỏi đáp](exercises/phase-01/lesson-01/README.md) · [Mã nguồn](exercises/phase-01/lesson-01/main.go)

### Bước đầu trên Ubuntu WSL2

Trong PowerShell, chạy `wsl -l -v` để kiểm tra Ubuntu có trong danh sách và cột VERSION là 2. Nếu Windows báo chưa cài WSL, cần hoàn tất cài đặt trước khi chạy các lệnh Linux bên dưới.

Mở thư mục `~/projects/web-learning` trong Ubuntu bằng VS Code với extension WSL. Kiểm tra góc dưới bên trái hiển thị tên môi trường WSL. Đường dẫn `/mnt/d/WebApp/web-learning` vẫn trỏ tới bản trên ổ D của Windows.

Chạy từng lệnh trong terminal của VS Code kết nối WSL.

~~~bash
pwd
type -a go
go version
ss -ltn 'sport = :8080'
~~~

pwd cho biết thư mục hiện tại. type liệt kê các lệnh cùng tên. go version xác nhận bản Go thực sự được gọi. ss lọc socket TCP đang lắng nghe trên cổng 8080, hiển thị địa chỉ dạng số. Nếu chỉ có tiêu đề thì chưa thấy listener tại thời điểm kiểm tra.

### Mục tiêu thực hành sau khi xác nhận môi trường

Trong bản Ubuntu, thư mục `exercises/phase-01/lesson-01` đã có go.mod do lệnh `go mod init example.com/lesson01` tạo. Đã có main.go. Tại thư mục này dùng `go run .` để biên dịch và chạy package hiện tại trên 127.0.0.1:8080. Chưa cần framework hoặc database.

| Yêu cầu | Kết quả mong đợi |
|---|---|
| GET / | 200 HTML có liên kết đến /api/health |
| GET /api/health | 200 JSON với {"status":"OK","message":"Backend is running"} |
| GET /missing | 404 |
| POST /api/health | 405 và Allow: GET |

Ghi log method và path. Dùng DevTools Network cùng curl -i để đối chiếu status, Content-Type và body. GET /api/info trả JSON gồm name, version, environment.

Các tệp server.js và package.json ở thư mục gốc thuộc [bản Node.js tham khảo](docs/node-reference.md), chạy trên cổng 3000.
