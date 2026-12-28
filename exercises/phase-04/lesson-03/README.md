# Bài 4.3 · Review SQL cho Task Service

A và B ôn CRUD, phân trang (6 phút). C và D kiểm tra JOIN và dashboard (9 phút). E kiểm tra phạm vi ghi (5 phút). Tùy chọn xem toàn bộ [lab.sql](lab.sql).

Chạy từ thư mục gốc bằng lệnh dưới đây. Bảng tạm rút gọn từ Bài 4.2, bỏ các cột không dùng. Script dừng nếu có lỗi SQL và kết thúc bằng ROLLBACK. Go vẫn dùng RAM.

```bash
psql -X -d personal_task_lab -P null=NULL -f exercises/phase-04/lesson-03/lab.sql
```

## A · Theo dấu dữ liệu

SQL mô tả kết quả cần lấy hoặc thay đổi. PostgreSQL chọn cách thực hiện. INSERT tạo 6 dòng. UPDATE đánh dấu ID 1 đã xong và đưa ID 5 vào thùng rác bằng deleted_at. DELETE xóa hẳn dòng thử ID 6 trong giao dịch. RETURNING cho thấy ID thực tế bị tác động. SELECT đọc lại dữ liệu. API xóa task của dự án dùng xóa mềm để còn khôi phục.

## B · Alice thấy gì?

Trong lab, alice_active là view tạm đặt tên cho SELECT có WHERE owner_id='alice' AND deleted_at IS NULL. Từ 5 dòng còn lại, loại ID 4 của Bob và ID 5 trong thùng rác. ORDER BY created_at DESC, id DESC dùng ID phân xử khi thời gian bằng nhau. LIMIT 2 OFFSET 0 trả 3, 2. OFFSET 2 bỏ qua hai dòng đầu và trả 1. Nếu dữ liệu thay đổi giữa hai lượt đọc, offset vẫn có thể bị lệch.

## C · Đếm theo đúng đối tượng

Điều kiện ON g.task_id=t.id ghép từng task với mỗi tag tương ứng. ID 1 có router và wan, ID 2 có dns, ID 3 chưa có tag.

| Truy vấn đã chạy | Chuỗi ID | Số dòng | Số task phân biệt |
|---|---|---:|---:|
| INNER JOIN | 1, 1, 2 | 3 | 2 |
| LEFT JOIN | 1, 1, 2, 3 | 4 | 3 |

INNER JOIN trả đúng ba dòng một cách tình cờ. So cả ID để phát hiện mất task và lặp task. LEFT JOIN giữ task 3 với tag NULL. Khi hiển thị danh sách, chọn trang theo task trước rồi lấy các tag cho những ID đó để một task nhiều tag không chiếm hết trang.

## D · Dashboard

GROUP BY status gom các task cùng trạng thái. COUNT(*) đếm dòng trong mỗi nhóm. Truy vấn trực tiếp alice_active trả done 1, todo 2. Không có dòng in_progress nên UI cần hiển thị 0 nếu muốn đủ ba nhóm. Khi cần ghép tag, COUNT(DISTINCT t.id) đếm được 3 task trên 4 dòng LEFT JOIN. Nếu chỉ lọc theo tag, có thể dùng EXISTS để kiểm tra có tag khớp mà vẫn giữ một dòng cho mỗi task.

## E · Những câu hỏi khi duyệt SQL

- Phạm vi có đúng người và đúng trạng thái xóa? SELECT đếm thử cho kết quả 5 dòng toàn bảng, 4 của Alice, 3 của Alice ngoài thùng rác. Thiếu WHERE trong UPDATE sẽ tác động cả 5 dòng.
- Ai cung cấp owner_id? Trong lab dùng tên giả. Trong API, Go lấy danh tính đã xác minh và truyền giá trị qua tham số SQL. Tránh nối chuỗi từ request vào SQL.
- Thao tác sửa một task tác động bao nhiêu dòng? Thử sửa ID 4 của Bob với điều kiện Alice cho kết quả UPDATE 0. API cần xử lý trường hợp không có dòng phù hợp. Nếu cập nhật nhiều dòng ngoài dự kiến, cần rollback trước khi commit.
- Số liệu đúng ở mức nào? Đối chiếu danh sách ID, từng nhóm và tổng. Một truy vấn chạy thành công vẫn có thể đếm sai.

## Hỏi đáp

**Tại sao không dùng DELETE cho nút đưa vào thùng rác?** Sau khi commit, dòng đã bị xóa khỏi bảng và không thể khôi phục chỉ bằng cách đặt deleted_at về NULL. Trong lab chỉ xóa cứng dòng thử riêng.

### Đáp án cuối bài

1. 100 task, mỗi task 5 tag tạo 500 dòng sau JOIN. COUNT(*) trả 500.
2. Với 101 truy vấn cho 100 task, kiểm tra N+1. Thử lấy task và tag theo hai truy vấn theo lô, đo lại p95, CPU, số truy vấn và đối chiếu dữ liệu cùng tải trước khi duyệt tăng CPU. Mốc 2 giây là tình huống giả định.
3. LIMIT 20 sau JOIN giới hạn dòng. Nếu mỗi task có 5 tag và các dòng cùng task đứng liền nhau, trang đầu chỉ chứa 4 task. Chọn trang theo task trước rồi lấy tag.
