# Giai đoạn 2 · Bài 1 · Cùng 404, sửa ở đâu?

1. Theo dấu request qua các hàm trong một tiến trình Go (2 phút).
2. Đối chiếu HTTP status và log theo request ID (3 phút).
3. Chọn bước điều tra trước khi duyệt thay đổi (3 phút).

Cốt lõi là 1 → 2 → 3. Cú pháp Go bên dưới để tra cứu.

## 1. Ai chịu trách nhiệm?

Tương tự API đọc trạng thái cổng LAN trên router, đường dẫn sai khác với truy vấn đúng đường dẫn nhưng thiết bị không có cổng được hỏi. Trong [main.go](main.go), newHandler cấp X-Request-ID trước khi ServeMux chọn route. Handler đọc ID và chuyển sang số. TaskService.Get điều phối tra cứu. MemoryStore.Find trả về dữ liệu và cờ found. Handler đổi kết quả thành HTTP. Các lớp này là các hàm trong cùng tiến trình, không gọi qua mạng.

Nếu chỉ đếm 404, ta không biết cần sửa URL hay kiểm tra dữ liệu. Mã request nối các dòng log của cùng một lần gọi. Bộ đếm chỉ phân biệt request trong một lần chạy demo, sẽ lặp sau restart. Đây không phải mã người dùng.

## 2. Kiểm chứng trên loopback

Trong thư mục này, go run . chạy server trên 127.0.0.1:8080. Chạy lệnh dưới ở terminal khác. curl -i hiện cả header để lấy X-Request-ID. Dừng bằng Ctrl+C.

```bash
for path in tasks/1 task/1 tasks/99 tasks/abc; do
  curl -i "http://127.0.0.1:8080/api/$path"
done
```

Đã chạy go vet, go build và bốn GET bằng curl trên WSL2. Server đã dừng.

| ID | Path | Status | Bằng chứng |
|---|---|---|---|
| 1 | /api/tasks/1 | 200 | store found=true, trả Learn Go |
| 2 | /api/task/1 | 404 | router route_not_found, thiếu s |
| 3 | /api/tasks/99 | 404 | service task_id=99, store found=false, handler task_not_found |
| 4 | /api/tasks/abc | 400 | handler invalid_id, chưa đến store |

## 3. Quyết định vận hành

Nếu 404 tăng sau deploy, tách theo reason và phiên bản trước khi quyết định rollback. Với route_not_found, đối chiếu URL thực tế với hợp đồng API và quy tắc rewrite. Với task_not_found, kiểm tra ID và dữ liệu đúng môi trường. Không dùng từng request ID làm nhãn metric vì số giá trị tăng theo lượng request.

**Tự kiểm tra**. Sau khi cập nhật UI, GET /api/task/1 trả route_not_found nhưng gọi trực tiếp /api/tasks/1 vẫn trả 200. AI đề xuất khôi phục dữ liệu. Bạn sẽ yêu cầu bằng chứng gì ở browser và gateway trước khi duyệt?

## Tra cứu Go và hỏi đáp

Task là struct gom ID và Title. TaskReader là interface quy định hàm Find. MemoryStore là map chỉ đọc có một task mẫu. Nếu thay bằng PostgreSQL sau này, cần phân biệt lỗi truy vấn với không tìm thấy bản ghi. Bản này chưa có database, lưu bền hay xác thực.

**Không có log ở service có nghĩa Go chưa nhận request?** Request 2 và 4 đều vào Go, nhưng dừng trước service vì hai lý do khác nhau. Hãy tìm log đầu vào theo request ID.

**Vì sao chọn B?** Route là GET /api/tasks/{id}. Log router nhận /api/task/1 chỉ cho biết đường dẫn sai tại Go. So sánh Request URL trong DevTools với đường dẫn vào và ra của gateway nếu có. Nếu browser đã gửi sai, sửa frontend. Nếu đường dẫn đổi ở gateway, kiểm tra rewrite. Xác nhận lại bằng thao tác trên UI với task 1 và theo dõi tỷ lệ route_not_found sau khi sửa. Thêm instance không sửa được đường dẫn.
