# Bài 4.1 · Dữ liệu sống ở đâu sau khi restart?

1. RAM của Go (3 phút).
2. Tiến trình PostgreSQL và dữ liệu trên đĩa (5 phút).
3. Tùy chọn · Phân biệt persistence và backup (2 phút).

## Hai phép thử độc lập

Giống như router có bảng kết nối đang hoạt động và cấu hình WAN lưu trên flash, vòng đời dữ liệu phụ thuộc vào nơi lưu. Mục tiêu là task đã tạo vẫn đọc được sau khi thay tiến trình.

### 1. Go

Trong [main.go](../../../backend/cmd/api/main.go), mỗi lần chạy server, memory.New() tạo một kho mới. Chạy bản build từ backend bằng một tiến trình riêng trên cổng trống 8080. Từ terminal khác, tạo task rồi đọc danh sách.

```bash
curl -H 'Content-Type: application/json' -d '{"title":"Check WAN"}' http://127.0.0.1:8080/api/tasks
curl http://127.0.0.1:8080/api/tasks
```

Dừng tiến trình Go, chạy lại cùng bản build và chỉ gọi GET. Quan sát total từ 1 xuống 0. Không cần reboot WSL để tái hiện. Nếu chạy hai instance, mỗi instance cũng có map riêng.

### 2. PostgreSQL

Đã cài PostgreSQL 18.7 trong Ubuntu WSL, cluster 18/main, TCP localhost cổng 5432. Role hieutv sở hữu database personal_task_lab. Lệnh psql dưới đây dùng Unix socket local. psql là chương trình khách, server PostgreSQL xử lý SQL. Thư mục dữ liệu của cluster là /var/lib/postgresql/18/main.

Đã chạy một lần trong psql kết nối tới personal_task_lab. CREATE TABLE tạo bảng thử riêng. BEGIN mở giao dịch, INSERT thêm dòng và COMMIT xác nhận giao dịch.

```sql
CREATE TABLE persistence_demo (id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY, title text NOT NULL);
BEGIN;
INSERT INTO persistence_demo (title) VALUES ('Check WAN');
COMMIT;
SELECT * FROM persistence_demo;
```

Để kiểm tra lại, chỉ cần đọc bảng trước và sau restart. Lệnh restart ngắt các kết nối của cả cluster, chỉ dùng khi không có công việc khác đang chạy trên cluster lab.

```bash
psql -X -d personal_task_lab -c 'SELECT * FROM persistence_demo;'
sudo pg_ctlcluster 18 main restart
psql -X -d personal_task_lab -c 'SELECT * FROM persistence_demo;'
```

Cả hai lần đều đọc được ID 1, Check WAN. PostgreSQL sử dụng RAM để xử lý nhanh và lưu trạng thái bền vững trên đĩa. Với cấu hình mặc định, khi xác nhận commit cho bảng thường, server đã ghi bền vững nhật ký thay đổi (WAL) để có thể phục hồi ngay cả khi một số trang dữ liệu còn chờ ghi. Thử nghiệm này kiểm tra restart có kiểm soát, chưa mô phỏng mất điện.

## Hỏi đáp vận hành

**Cài PostgreSQL xong API đã giữ được task chưa?** Chưa. API vẫn gọi memory.New(). Sau này cần triển khai Store dùng PostgreSQL và nối vào Go. Tiêu chí nghiệm thu là POST qua API, restart Go rồi GET vẫn trả đúng task.

**Vì sao còn cần backup?** Xóa nhầm một dòng rồi commit thì thay đổi đó cũng tồn tại sau restart. Cần bản sao và quy trình khôi phục đã kiểm thử để xử lý dữ liệu mất hoặc hỏng.

**Câu hỏi dự đoán** Sau khi Go dùng PostgreSQL và đã commit, nếu database tạm dừng, API có đọc được task ngay không? Khi database hoạt động lại với cùng thư mục dữ liệu thì sao?

### Kết quả thảo luận

1. Restart Go giữ được task đã commit trong PostgreSQL. Bản Go hiện tại vẫn dùng RAM.
2. Khi PostgreSQL dừng và không có cache, API không lấy được danh sách. Kết nối có thể bị từ chối ngay hoặc hết thời gian chờ. Đề xuất trả HTTP 503 khi database tạm thời không khả dụng. Trả 200 với danh sách rỗng sẽ khiến UI hiểu sai rằng người dùng chưa có task.
3. Đã thử bằng hai phiên psql độc lập trên cùng primary với mức cô lập Read Committed. Phiên A tạo bảng thử rồi mở giao dịch thêm một dòng. Phiên B đếm được 0 trước khi A commit và 1 khi chạy lại SELECT sau commit. Đã xóa bảng thử. Nếu đọc từ replica đang đồng bộ chậm hoặc dùng giao dịch Repeatable Read đã lấy snapshot cũ, kết quả có thể khác.
