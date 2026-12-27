# Task Service

Trong thư mục backend, chạy `go run ./cmd/api` để mở HTTP tại 127.0.0.1:8080. Dừng bằng Ctrl+C. Chỉ dùng dữ liệu mẫu, chưa xác thực, mất dữ liệu khi restart. Chạy `go vet ./...` và `go test ./...` để kiểm tra.

[Hợp đồng](../exercises/phase-03/lesson-01/README.md) · [Thực nghiệm](../exercises/phase-03/lesson-03/README.md)

HTTP → task.Service → task.Store. memory.Store bảo vệ kiểm tra và ghi bằng một khóa chung. Chỉ chạy một instance có dữ liệu RAM. GET /api/tasks hỗ trợ [lọc, tìm kiếm và phân trang](../exercises/phase-03/lesson-05/README.md), mặc định trả tối đa 20 task mới nhất. Chưa có gateway, PostgreSQL hoặc giao tiếp liên dịch vụ.

Tạo và sửa task cần Content-Type application/json. Xem [giới hạn, mã lỗi và log](../exercises/phase-03/lesson-04/README.md). Dùng X-Request-ID để đối chiếu phản hồi với log JSON của Go.

## Kiểm tra truy cập bộ nhớ đồng thời

Trên Ubuntu WSL2, dùng gcc và libc6-dev. Kiểm tra `go env CGO_ENABLED` trả về 1. Trong thư mục backend, chạy toàn bộ test với Race Detector rồi lặp lại tình huống xóa cha đồng thời với tạo con.

```bash
go test -race -count=1 ./...
go test -race -count=20 -run '^TestConcurrentDeleteCreate$' ./internal/httpapi
```

Race Detector theo dõi truy cập bộ nhớ thiếu đồng bộ. Test còn kiểm tra trạng thái cuối để phát hiện lỗi nghiệp vụ ngay cả khi không có data race.
