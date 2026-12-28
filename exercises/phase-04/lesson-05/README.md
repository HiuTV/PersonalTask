# Bài 4.5 · Duyệt index cho danh sách task

A–B hiểu cách tìm dữ liệu (8 phút), C–D đo và đọc kế hoạch (10 phút), E–F đánh giá thứ tự cột và chi phí (8 phút), G quyết định (4 phút). Tùy chọn đọc [toàn bộ kết quả](results.txt).

## A–B · Vì sao LIMIT 20 vẫn chậm?

Cần 20 task todo mới nhất của user-42 ngoài thùng rác. Khóa chính sắp theo ID, trong khi điều kiện tìm kiếm dùng chủ sở hữu và trạng thái. PostgreSQL có thể phải xét cả triệu dòng để biết dòng nào đủ điều kiện. Planner chọn kế hoạch theo chi phí ước lượng.

B-tree có nút gốc, các nút trung gian và trang lá được sắp theo khóa. So sánh khóa để chọn nhánh, đến trang lá rồi đọc tiếp những mục liền nhau. Index lưu khóa và vị trí dòng. Trong lab, PostgreSQL còn phải lấy title từ bảng. Nếu cần phần lớn bảng, quét tuần tự có thể hiệu quả hơn.

## C · Kiểm chứng

Chạy tại thư mục gốc khi có đủ dung lượng cho hai bảng triệu dòng, index và WAL. [lab.sql](lab.sql) tạo schema riêng trong transaction, dùng dữ liệu giả và rollback cuối bài. EXPLAIN ANALYZE thực thi cả lệnh ghi, chỉ dùng script này trên lab. ROLLBACK không xóa chi phí I/O hay WAL đã phát sinh.

```bash
psql -X -d personal_task_lab -f exercises/phase-04/lesson-05/lab.sql
```

Script tạo 1 triệu task cho 1.000 người, 3 trạng thái, xóa mềm mỗi dòng thứ 17. ANALYZE cập nhật thống kê. View page chứa truy vấn sau.

```sql
SELECT id, title, created_at FROM tasks
WHERE owner_id='user-42' AND status='todo' AND deleted_at IS NULL
ORDER BY created_at DESC, id DESC LIMIT 20;
```

Đo một lần làm nóng rồi lấy trung vị 5 lần EXPLAIN ANALYZE mỗi cấu hình trên PostgreSQL 18.7 WSL. Đối chiếu 20 dòng bằng EXCEPT và số dòng, ID từ 999042 đến 939042 theo thứ tự giảm. Không bao gồm lập kế hoạch, truyền HTTP, đếm total hoặc tải đồng thời.

| Chỉ số | Chỉ khóa chính | Thêm task_feed |
|---|---:|---:|
| Trung vị thực thi SELECT | 25,612 ms | 0,018 ms |
| shared hit ở nút gốc của plan minh họa | 9.799 | 23 |
| Dung lượng index bổ sung | 0 | 47 MB |
| Trung vị INSERT 20.000 dòng | 33,783 ms | 100,791 ms |

## D · Đọc EXPLAIN (ANALYZE, BUFFERS)

Đọc từ thao tác lấy dữ liệu lên nút Limit. Trước khi thêm index, Parallel Seq Scan chia việc cho ba tiến trình gồm hai worker và tiến trình chính. Rows Removed by Filter 333228 là trung bình mỗi lượt với loops=3. Sort giữ các dòng đầu theo thứ tự cần lấy, Gather Merge hợp nhất kết quả.

Sau khi thêm index, Index Scan dùng owner_id và status rồi Limit dừng ở 20. Không còn Sort riêng. shared hit đếm lượt tìm thấy block trong bộ đệm PostgreSQL, không phải số lần đọc đĩa. Không cộng dồn các nút con vào số của nút cha. cost là đơn vị ước lượng của planner. Execution Time là thời gian thực thi tính theo ms. Các plan minh họa đo riêng (30,140 và 0,022 ms), nên khác trung vị.

## E · Thứ tự cột

```sql
CREATE INDEX task_feed ON tasks (owner_id, status, created_at DESC, id DESC)
WHERE deleted_at IS NULL;
```

Đây là B-tree nhiều cột và là partial index vì chỉ chứa task chưa xóa. Sau khi cố định owner_id và status, các mục đã theo đúng thứ tự cần đọc. ID phân xử khi trùng thời gian. Bỏ status thì thứ tự thời gian chỉ đúng trong từng nhóm trạng thái. Lần thử này PostgreSQL dùng Bitmap Index Scan để tìm ID dòng, Bitmap Heap Scan lấy 942 dòng rồi Sort, tổng 1,106 ms. Nếu màn hình thường xem mọi trạng thái, thử (owner_id, created_at DESC, id DESC) với cùng điều kiện xóa mềm trước khi duyệt. Chưa đo phương án này.

## F · Chi phí

Bảng chính 76 MB, index khóa chính 21 MB, task_feed thêm 47 MB tại mốc 1 triệu dòng. Hai bảng cùng dữ liệu ban đầu nhận 5 lô giống nhau, mỗi lô 20.000 dòng, luân phiên thứ tự chạy. Cả hai đạt 1.100.000 dòng. Thêm index khiến INSERT phải duy trì thêm cây. Thời gian đo gồm quét bảng chứa lô, chưa gồm commit. Có lô lên đến 249,270 ms, cần đo thêm trước khi dự báo tải thật. Tỷ lệ gần 3 lần chỉ áp dụng cho thí nghiệm này.

## G · Quyết định và hỏi đáp

**Có duyệt ngay cho production?** Đề xuất thử task_feed nếu truy vấn lọc trạng thái phổ biến. Đo p95 đọc và ghi, thông lượng, tỷ lệ lỗi, dung lượng và đối chiếu ID cùng tải. Nếu vượt ngân sách ghi hoặc không cải thiện truy vấn mục tiêu, gỡ index thử và đo lại. Lab đã rollback toàn bộ schema. Backend Go vẫn dùng RAM.

**Có nên tạo index cho mọi cột?** Mỗi index tiêu tốn dung lượng và công duy trì. Một index đơn trên status có thể khớp quá nhiều dòng và vẫn cần sort. Chọn theo truy vấn thực tế, tần suất và chi phí thay đổi dữ liệu.

### Thảo luận cuối bài

1. Với 95% yêu cầu đọc, người học đồng ý thử index và yêu cầu kiểm tra độ ổn định của cả đọc lẫn ghi. Đo p95 riêng từng nhóm dưới cùng tải và xác nhận bao nhiêu truy vấn đọc thực sự hưởng lợi. Ví dụ giả định, nếu p95 ghi tăng từ 80 lên 160 ms trong khi mục tiêu là 100 ms, cần xem lại dù chỉ 5% yêu cầu là ghi.
2. Index (owner_id, status, created_at) hỗ trợ lọc owner_id. Khi bỏ điều kiện status, thời gian được sắp trong từng nhóm trạng thái. Lab ghi nhận PostgreSQL lấy 942 dòng rồi sắp xếp lại. Nếu thường xem mọi trạng thái, cân nhắc đo thêm index (owner_id, created_at DESC, id DESC) với truy vấn dùng id để phân xử thời gian trùng.
3. Chọn B cho bảng 50 dòng. Quét tuần tự vài trang dữ liệu có thể rẻ hơn đi qua index rồi truy cập bảng. Xem thời gian, số block truy cập và tần suất trước khi thêm index.
