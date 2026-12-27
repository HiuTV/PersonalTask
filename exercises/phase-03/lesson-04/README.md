# Bài 4 · Validation, lỗi và log

1. Theo dấu request lỗi từ client đến log (3 phút).
2. Kiểm tra giới hạn và hợp đồng lỗi (4 phút).
3. Phân biệt lỗi nghiệp vụ và panic (3 phút).

Mục 1–3 là cốt lõi. Đọc mã là tùy chọn.

## 1. Trust boundary

Trình duyệt có thể kiểm tra dữ liệu để phản hồi nhanh. Người dùng cũng có thể gửi request trực tiếp qua curl. Go phải tự kiểm tra dữ liệu trước khi ghi. Trong backend chạy go run ./cmd/api rồi dùng terminal thứ hai.

```bash
curl -i http://127.0.0.1:8080/api/tasks --json '{"title":"WAN","owner_id":7}'
```

Quan sát trên WSL2, request bị từ chối vì owner_id không nằm trong danh sách trường được phép. Chưa có đăng nhập hay bảo vệ dữ liệu theo tài khoản. Khi triển khai, Go xác minh token và quyền sở hữu riêng.

```json
{"error":{"code":"invalid_input","request_id":"4b1f6b1acdb8bda4e93a4a309e421381"}}
```

Giá trị request_id khớp X-Request-ID và log. Mỗi lần gọi tạo ID ngẫu nhiên mới tại Go. Chưa có trace xuyên service. Khi có gateway, cần liên kết ID hai chặng.

```json
{"time":"2026-12-28T00:34:44.586249397+07:00","level":"INFO","msg":"request","request_id":"4b1f6b1acdb8bda4e93a4a309e421381","method":"POST","route":"POST /api/tasks","status":400,"reason":"invalid_input","duration_us":116}
```

duration_us đo thời gian trong middleware, không gồm đường truyền đến browser. Dùng route mẫu, status và reason để thống kê. Chỉ dùng request_id để tìm log. Không ghi body, query hay Authorization vào access log.

## 2. Hợp đồng

[Handler](../../../backend/internal/httpapi/handler.go) đọc tối đa 1 MiB cho JSON tạo và sửa task. Quá giới hạn trả 413 body_too_large. Thiếu hoặc sai Content-Type application/json trả 415 unsupported_media_type. JSON sai, trường lạ, UTF-8 đầu vào lỗi hoặc vi phạm giới hạn trả 400 invalid_input. [Service](../../../backend/internal/task/service.go) áp dụng ngưỡng thử nghiệm 200 rune cho title sau khi trim, 5.000 cho description, 20 tag, mỗi tag không trắng và tối đa 40 rune. Rune có thể khác số ký tự nhìn thấy. Các giới hạn này cần đánh giá theo dữ liệu sử dụng.

404 route_not_found cần đối chiếu đường dẫn, 404 task_not_found cần kiểm tra ID và thùng rác. 405 method_not_allowed kèm Allow. 409 báo xung đột nghiệp vụ theo Bài 1. Phạm vi JSON lỗi là các lỗi do ứng dụng xử lý. HTTP server có thể từ chối request trước middleware.

## 3. Xử lý sự cố

[Middleware](../../../backend/internal/httpapi/middleware.go) bắt panic trong goroutine xử lý request. Trước khi gửi header, trả 500 internal_error. Khi đã gửi header, hủy luồng phản hồi và ghi aborted. Status đã gửi có thể là 200 dù response bị gián đoạn. Recovery không hoàn tác dữ liệu đã ghi. Không tự retry POST nếu chưa kiểm tra kết quả.

**Kiểm chứng**. Đã chạy go vet ./..., go build và go test -count=1 ./... với 5 hàm test gồm quy tắc cha con, đồng thời, validation và hai thời điểm panic. curl trả 400 khi thêm owner_id, 201 khi chỉ gửi title, 405 với PUT và 404 khi đọc ID 2. Đã dừng server. Panic được mô phỏng ở [test](../../../backend/internal/httpapi/middleware_test.go), không mở route gây lỗi.

**Tự kiểm tra**. Sau khi cập nhật UI, lỗi 415 tăng mạnh nhưng 500 không tăng. Bạn muốn so sánh thông tin nào giữa request thành công và thất bại trước khi quyết định rollback?

**Đáp án C**. Đối chiếu Content-Type trong Request Headers trước và sau deploy. Trên WSL2, cùng POST /api/tasks với body {"title":"WAN"} trả 201 khi gửi application/json, 415 unsupported_media_type khi gửi text/plain hoặc bỏ header. Đã dừng server. Đây là kiểm chứng hành vi của Go. Muốn xác định lỗi production, kiểm tra cả header tại browser và sau gateway. Nếu bản UI mới làm sai header, rollback hoặc sửa rồi xác nhận tỷ lệ 201 phục hồi và 415 giảm.
