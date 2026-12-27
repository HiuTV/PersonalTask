# Bài 3 · CRUD và mở lại task cha

1. Tạo và đọc task (5 phút).
2. Kiểm tra trạng thái và thùng rác (5 phút).
3. Đối chiếu khi hai thao tác chạy đồng thời (5 phút).

Ba phần là cốt lõi. Đọc mã là tùy chọn. Xem [cách chạy](../../../backend/README.md). Khi server vừa khởi động với dữ liệu rỗng, chạy lần lượt trong terminal khác.

```bash
url=http://127.0.0.1:8080/api/tasks
curl -i "$url" --json '{"title":"Release","status":"done"}'
curl -i "$url" --json '{"title":"WiFi","parent_id":1,"status":"done"}'
curl -i -X PATCH "$url/2" --json '{"status":"todo"}'
curl -i "$url/1"
curl -i -X DELETE "$url/1"
```

Quan sát trên WSL2. Sau PATCH, WiFi thành todo, Release thành in_progress, updated_at hai bản ghi trùng nhau. DELETE cha trả 409 active_subtasks. UI cần tải lại cha sau khi cập nhật con. Hoàn thành con cuối không tự hoàn thành cha.

[HTTP](../../../backend/internal/httpapi/handler.go) đọc JSON trước khi lấy khóa. [Service](../../../backend/internal/task/service.go) kiểm tra trước khi ghi, mở lại cha khi tạo, mở lại hoặc khôi phục con chưa done. [Store](../../../backend/internal/memory/store.go) giữ khóa đến khi ghi xong cả hai. Đây là đồng bộ trong một process. Khi dùng PostgreSQL, cần transaction và kiểm soát truy cập đồng thời cho cùng nhóm task.

[Test](../../../backend/internal/httpapi/handler_test.go) kiểm tra B2, khôi phục, lỗi đầu vào và 50 lần tạo con đồng thời với xóa cha. Chỉ chấp nhận hai trạng thái cuối, cả hai còn hoạt động hoặc không còn task hoạt động. go vet, go build và go test đã qua. Sau khi cài gcc và libc6-dev trên WSL, go test -race -count=1 ./... đã qua. Chạy riêng TestConcurrentDeleteCreate 20 lần (1.000 lượt) cũng không báo data race. Kết quả chỉ bao phủ những đường chạy đã kiểm thử.

**Vì sao giữ cha và con chung service?** Một hành động cần thay đổi hai bản ghi nhất quán. Tách chúng ra sẽ cần phối hợp qua mạng khi một phía lỗi. Module thông báo có thể tách sau vì người dùng có thể nhận thông báo muộn mà trạng thái task vẫn đúng.

## Hỏi đáp · Khi Notification Service ngừng hoạt động

Người học chọn C theo [ADR 005](../../../docs/decisions/README.md). Task hoàn thành ngay khi lưu thành công. Thông báo có thể xuất hiện muộn. Bản RAM chưa có chức năng này.

**Nếu Task Service vừa ghi done thì bị restart?** Đề xuất ghi trạng thái và một dòng trong bảng outbox của Task Service trong cùng transaction PostgreSQL. Nếu một bước lỗi thì rollback cả hai. Sau commit, worker đọc các dòng chưa gửi, thử gửi lại với khoảng chờ tăng dần và chỉ đánh dấu đã giao khi bên nhận xác nhận lưu thành công.

**Nếu đã nhận nhưng mất phản hồi?** Worker có thể gửi lại cùng event_id. Notification Service lưu thông báo với ràng buộc duy nhất trên event_id và người nhận, xác nhận lại khi gặp sự kiện đã xử lý. PATCH done khi đã done không tạo sự kiện. Mở lại rồi hoàn thành lần nữa là lần chuyển trạng thái mới, có event_id mới.

**Kế hoạch nghiệm thu khi triển khai**. Tắt Notification Service, hoàn thành task, restart worker rồi bật lại service. Giả lập mất xác nhận và kiểm tra chỉ có một thông báo cho mỗi người nhận của sự kiện đó. Theo dõi số lượng và tuổi của sự kiện chờ lâu nhất.
