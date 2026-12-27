# Bài 1 · Yêu cầu sản phẩm và hợp đồng Task API

1. Phạm vi sản phẩm và đánh đổi (3 phút).
2. Dữ liệu và hợp đồng HTTP (4 phút).
3. Nghiệm thu qua hành vi người dùng (3 phút).

Ngày 28/12/2026, người học chọn 1B 2B 3B 4B 5A 6C 7B 8A 9B 10C. Phần cốt lõi là 1–3. Cách lưu PostgreSQL là tham khảo cho giai đoạn sau. Các quy tắc chi tiết dưới đây là đề xuất triển khai. CRUD đã có ở Bài 3. Tìm kiếm, lọc nâng cao và phân trang thuộc Bài 5.

## 1. Phạm vi đã chọn

| Lựa chọn | Hành vi | Tác động đến hệ thống |
|---|---|---|
| 1B | todo, in_progress, done. Chuyển trực tiếp và mở lại được | Dashboard đếm theo status. Tránh lưu thêm cờ completed dễ mâu thuẫn |
| 2B | low, medium, high | Lọc theo priority. Khi sắp xếp dùng thứ tự nghiệp vụ |
| 3B | Hạn chót tùy chọn | Lưu thời điểm UTC, UI hiển thị theo múi giờ. Tính quá hạn khi đọc để tránh cờ lỗi thời |
| 4B | Thùng rác và khôi phục | Lưu deleted_at. Mọi truy vấn thông thường phải loại bản ghi đã xóa. Dữ liệu vẫn chiếm bộ nhớ |
| 5A | Cho phép trùng tên | Tra cứu theo ID. Không đặt ràng buộc duy nhất cho title. Xử lý retry là vấn đề riêng |
| 6C | Nhiều tag | Khi sang SQL có thể dùng bảng liên kết task và tag. Phân trang theo task để tránh trả trùng |
| 7B | Một cấp task con | parent_id tham chiếu task gốc. Kiểm tra khi tạo để ngăn cấp thứ ba |
| 8A | Chưa có task lặp trong MVP | Chưa cần lịch sinh task hoặc xử lý trùng khi chạy lại |
| 9B | Thông báo trong ứng dụng về sau | Sau khi có danh tính, xác định người nhận và trạng thái đã đọc. Chưa cần dịch vụ gửi email |
| 10C | Giao diện Việt và Anh về sau | API dùng mã ổn định, UI dịch nhãn và lỗi. Giữ nguyên nội dung người dùng nhập |

Đề xuất Giai đoạn 3 làm mục 1–7 trong cùng tiến trình Go. Làm CRUD trước, sau đó thêm quan hệ cha con, khôi phục và lọc. Chỉ dùng dữ liệu mẫu trên 127.0.0.1:8080. Restart làm mất cả dữ liệu lẫn thùng rác. Tới PostgreSQL mới lưu bền. Khi có xác thực, Go lấy chủ sở hữu từ token đã xác minh và kiểm tra cả task cha, con, tag và thùng rác.

## 2. Mô hình Task và hợp đồng đề xuất

Ví dụ gửi POST /api/tasks. Chỉ title bắt buộc, bỏ khoảng trắng hai đầu rồi kiểm tra khác rỗng.

```json
{"title":"Kiểm tra WAN","priority":"high","tags":["router","wan"]}
```

Ví dụ phản hồi 201 với Location: /api/tasks/42. Đổi high thành medium nếu khi tạo bỏ qua priority.

```json
{
  "id": 42,
  "title": "Kiểm tra WAN",
  "description": "",
  "status": "todo",
  "priority": "high",
  "due_at": null,
  "tags": ["router", "wan"],
  "parent_id": null,
  "created_at": "2026-12-28T03:00:00Z",
  "updated_at": "2026-12-28T03:00:00Z",
  "deleted_at": null
}
```

ID là số nguyên dương do server cấp. title và description là chuỗi. Khi tạo, mặc định description rỗng, status todo, priority medium, tags là mảng chuỗi rỗng. Bỏ qua due_at và parent_id thì nhận null. Thời gian dùng RFC 3339 với múi giờ, trả UTC. Quá hạn khi có hạn trong quá khứ, chưa done và chưa xóa.

| Yêu cầu | Kết quả |
|---|---|
| GET /api/health | 200 khi server phản hồi |
| POST /api/tasks | 201, trả task và Location |
| GET /api/tasks | 200, trả tasks và total sau lọc, trước phân trang. Danh sách rỗng là [] |
| GET /api/tasks/{id} | 200, trả task đang tồn tại ngoài thùng rác |
| PATCH /api/tasks/{id} | 200, trả task sau cập nhật |
| DELETE /api/tasks/{id} | 204, body rỗng. Chuyển vào thùng rác |
| POST /api/tasks/{id}/restore | 200, trả task vừa khôi phục với ID cũ |

PATCH chỉ nhận title, description, status, priority, due_at và tags. Trường bị bỏ qua giữ nguyên. due_at bằng null bỏ hạn. tags thay toàn bộ danh sách, [] xóa hết tag. parent_id chỉ đặt lúc tạo. Từ chối trường lạ và trường do server quản lý. Nếu một trường sai, từ chối toàn bộ. Chỉ đổi updated_at khi dữ liệu thay đổi.

GET /api/tasks?status=todo&priority=high&tag=wan&q=WAN&page=1&limit=20 kết hợp các bộ lọc bằng AND. q tìm trong title. Mặc định page=1, limit=20, tối đa 100, sort=-created_at rồi id giảm dần để ổn định khi trùng thời điểm. Dùng trash=true để chỉ xem task đã xóa. Không tự động xóa vĩnh viễn trong bản này.

| Lỗi | HTTP | Mã cho UI |
|---|---|---|
| ID sai định dạng hoặc dữ liệu không hợp lệ | 400 | invalid_id hoặc invalid_input |
| Task không tồn tại hoặc đã xóa khi đọc thông thường | 404 | task_not_found |
| Gắn con vào một task con | 400 | invalid_parent |
| Xóa cha còn con ngoài thùng rác, kể cả done | 409 | active_subtasks |
| Đánh dấu cha done khi còn con chưa done ngoài thùng rác | 409 | incomplete_subtasks |
| Khôi phục con khi cha còn trong thùng rác | 409 | parent_deleted |
| Khôi phục task đang hoạt động | 409 | task_not_deleted |

Ví dụ lỗi khi xóa cha đang có con. UI dựa vào code để hiển thị thông báo theo ngôn ngữ.

```json
{"error":{"code":"active_subtasks"}}
```

## 3. Tiêu chí nghiệm thu cho các bài triển khai

- Tạo hai task cùng title, nhận hai ID khác nhau. Danh sách giữ cả hai.
- Chuyển todo thẳng sang done rồi mở lại. PATCH status sai kèm title mới trả 400 và giữ nguyên cả hai trường.
- Tạo hạn có múi giờ, kiểm tra cùng thời điểm UTC, bỏ hạn bằng null. Lọc nhiều tag không làm trùng task.
- Tạo cha và con. Thử thêm cháu nhận 400. Xóa cha còn con nhận 409. Xóa con rồi cha thì cả hai biến mất khỏi danh sách thường và xuất hiện trong thùng rác.
- Khôi phục con trước nhận 409. Khôi phục cha rồi con giữ nguyên ID và quan hệ. Khi tạo con đồng thời với xóa cha, không được để lại con hoạt động có cha đã xóa.
- Đo độ trễ khi lọc và phân trang trên cùng tải trước khi đề xuất thêm index. Không tính dữ liệu trong thùng rác vào dashboard.

**Quyết định B2 ngày 28/12/2026. Vì sao chặn xóa cha?** Tránh xóa dây chuyền ngoài ý muốn và giảm số trạng thái cần khôi phục. Đổi lại, người dùng phải xóa con trước. Task con đã done vẫn chặn xóa cha. Task con trong thùng rác không tham gia hai kiểm tra. Hoàn thành con cuối chỉ mở quyền đánh dấu cha done. Mọi thao tác bị chặn giữ nguyên dữ liệu.

**Nghiệm thu B2**. Cha có một con todo và một con done. PATCH cha sang done trả 409 incomplete_subtasks. Hoàn thành con còn lại rồi thử lại trả 200. DELETE cha vẫn trả 409 active_subtasks đến khi cả hai con vào thùng rác. Khi đó DELETE trả 204.

**Đã chọn B**. Mở lại con khi cha đã done tự chuyển cha về in_progress. Áp dụng cùng quy tắc khi tạo hoặc khôi phục con chưa done. Không mở lại cha đã vào thùng rác.
