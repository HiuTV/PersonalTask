# Task Service

API chạy trên 127.0.0.1 với PostgreSQL local. Chỉ dùng dữ liệu mẫu. Mọi request dùng chung chủ sở hữu local-demo, chưa có xác thực. [Bài 4.7](../exercises/phase-04/lesson-07/README.md) giải thích migration, khóa dòng và các tình huống lỗi.

[Giao diện Taskflow](http://127.0.0.1:8080/) dùng cùng origin với API. Go đóng gói các file cmd/api/ui khi build. GET /api/dashboard/summary đếm theo trạng thái của chủ sở hữu, bỏ qua thùng rác và phân trang. Xem [Bài 5.7](../exercises/phase-05/lesson-07/README.md).

## Chạy trên Ubuntu WSL

Database personal_task_dev đã được tạo và áp dụng migration 001 trên máy học. Trên máy mới cần PostgreSQL đang chạy, role trùng tên tài khoản Linux và một database personal_task_dev do role này sở hữu. Từ backend chạy các lệnh sau.

```bash
psql -X -d personal_task_dev -f migrations/001_tasks.sql
go run ./cmd/api
```

Từ terminal khác, dùng `curl http://127.0.0.1:8080/api/tasks`. Database mới trả danh sách rỗng. Dừng Go bằng Ctrl+C. Dữ liệu đã commit được giữ lại. GET /api/health chỉ kiểm tra tiến trình.

Xem [.env.example](.env.example) cho DATABASE_URL, DB_MAX_CONNS, DB_TIMEOUT và PORT. Go đọc biến môi trường đã export. File .env không được tự nạp. Nếu đổi DATABASE_URL, áp dụng migration vào cùng database đó. Ví dụ chạy thêm instance bằng `PORT=8081 go run ./cmd/api`.

Chạy `go vet ./...`, `go test -race ./...` và `python3 tests/integration.py`. Test Python dùng PostgreSQL tạm, cần bộ công cụ server PostgreSQL và Python 3. Chạy bằng tài khoản thường.

[Hợp đồng](../exercises/phase-03/lesson-01/README.md) · [Thực nghiệm](../exercises/phase-03/lesson-03/README.md)

HTTP → task.Service → task.Store. postgres.Store dùng pgxpool và giao dịch PostgreSQL. memory.Store dùng cho test và benchmark. GET /api/tasks hỗ trợ [lọc, tìm kiếm và phân trang](../exercises/phase-03/lesson-05/README.md), mặc định trả tối đa 20 task mới nhất. Chưa có gateway hoặc giao tiếp liên dịch vụ.

Tạo và sửa task cần Content-Type application/json. Xem [giới hạn, mã lỗi và log](../exercises/phase-03/lesson-04/README.md). Dùng X-Request-ID để đối chiếu phản hồi với log JSON của Go.

## Kiểm tra truy cập bộ nhớ đồng thời

Trên Ubuntu WSL2, dùng gcc và libc6-dev. Kiểm tra `go env CGO_ENABLED` trả về 1. Trong thư mục backend, chạy toàn bộ test với Race Detector rồi lặp lại tình huống xóa cha đồng thời với tạo con.

```bash
go test -race -count=1 ./...
go test -race -count=20 -run '^TestConcurrentDeleteCreate$' ./internal/httpapi
```

Race Detector theo dõi truy cập bộ nhớ thiếu đồng bộ. Test còn kiểm tra trạng thái cuối để phát hiện lỗi nghiệp vụ ngay cả khi không có data race.
