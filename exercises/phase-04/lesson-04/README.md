# Bài 4.4 · Transaction, ACID và khóa dòng

1. Gộp thao tác và hoàn tác (5 phút).
2. Tái hiện xung đột giữa xóa cha và tạo con (7 phút).
3. Khóa dòng, kiểm tra kết quả và chi phí vận hành (8 phút).

Tùy chọn học deadlock sau. [Quy tắc dự án](../../phase-03/lesson-02/README.md) yêu cầu cha có con đang hoạt động phải được giữ lại. Không tạo con khi cha đã bị xóa mềm.

## 1. Ranh giới transaction

BEGIN mở giao dịch. COMMIT xác nhận các thay đổi. ROLLBACK hủy thay đổi chưa commit. Trong lab, A đặt deleted=true rồi rollback. Đọc lại trả f (false). Sau commit, muốn sửa phải thực hiện một thay đổi mới.

| ACID | Áp dụng cho task |
|---|---|
| Atomicity | Khi mở lại con và cha trong cùng giao dịch, có thể hủy cả hai nếu bước sau lỗi. |
| Consistency | Dữ liệu cần thỏa các ràng buộc và quy tắc nghiệp vụ. Ứng dụng phải thực thi các quy tắc chưa được database bảo đảm. |
| Isolation | Quy định cách các giao dịch nhìn thấy thay đổi của nhau. Ở Read Committed, hai lần SELECT liên tiếp có thể thấy hai trạng thái đã commit khác nhau. |
| Durability | Với cấu hình lab mặc định, thay đổi đã commit trên bảng thường tồn tại sau restart như ở Bài 4.1. |

## 2. Thực nghiệm

Từ thư mục gốc chạy lệnh sau với PostgreSQL local đang hoạt động.

```bash
python3 exercises/phase-04/lesson-04/lab.py
```

[lab.py](lab.py) điều phối hai phiên psql như hai instance độc lập. Bảng rút gọn dùng deleted thay cho deleted_at để tập trung vào thứ tự thực thi. Hai phiên cần thấy cùng một bảng nên dùng schema riêng có tên ngẫu nhiên, sau đó xóa bảng và schema. Đã kiểm tra không còn schema lab sau khi chạy.

| Bước | Read Committed, đọc thường | Read Committed, cả hai dùng FOR UPDATE |
|---|---|---|
| A muốn xóa cha | Đọc cha, đếm 0 con | Khóa cha rồi đếm 0 con |
| B muốn tạo con | Thấy cha còn hoạt động, tạo con và commit | Phải chờ A, đã xác nhận bằng pg_blocking_pids |
| A xóa mềm và commit | Dùng kết quả kiểm tra trước đó | Nhả khóa sau commit |
| Kết quả | 1 con đang hoạt động có cha bị xóa | B thấy deleted=true, rollback. 0 con vi phạm |

Khóa ngoại vẫn hợp lệ vì dòng cha còn tồn tại. Truy vấn cuối ghép con với cha để đếm trường hợp vi phạm. Đây là hai lịch thực thi có kiểm soát, chưa phải phép đo hiệu năng hoặc bằng chứng cho mọi tình huống đồng thời.

## 3. Quyết định thiết kế

Đề xuất mọi đường ghi ảnh hưởng quan hệ cha con đều khóa cùng dòng cha trong transaction trước khi kiểm tra. Ví dụ rút gọn cho API tương lai dùng ID và chủ sở hữu đã xác minh.

```sql
SELECT id, deleted_at FROM tasks
WHERE id = $1 AND owner_id = $2
FOR UPDATE;
```

Giữ khóa trong lúc kiểm tra và ghi. Nếu B lấy khóa trước và tạo con, A cần chạy câu đếm con mới sau khi lấy khóa để thấy con đã commit. Khi đó A từ chối xóa theo quy tắc dự án. Đã chạy thứ tự ngược và xác nhận A chờ B, đếm được 1 con rồi rollback.

Không gọi dịch vụ ngoài trong lúc giữ khóa. Theo dõi thời gian chờ khóa, thời lượng transaction và p95. Nếu nhiều lệnh cùng sửa một cha, chúng có thể phải xếp hàng. Có thể kiểm chứng lại bằng cách chạy ba tình huống trong script. Backend Go vẫn dùng RAM.

## Hỏi đáp

**Mutex Go đã đủ chưa?** Mỗi process giữ khóa riêng trong RAM. Khi hai instance ghi cùng PostgreSQL, khóa dòng có thể phối hợp cả hai nếu chúng cùng tuân thủ quy trình.

**FOR UPDATE có chặn mọi người xem task?** SELECT thông thường vẫn đọc phiên bản đã commit. Trong lab B chờ vì cũng yêu cầu khóa xung đột trên chính dòng cha.

**CPU 15% mà API chậm thì kiểm tra gì?** Người học ưu tiên kiểm tra khóa và transaction. Xem pg_stat_activity, pg_blocking_pids và thời gian chờ lấy kết nối từ pool để phân biệt chờ trong database với chờ ở Go.

**Thông báo mất 10 giây thì sao?** Theo ADR 005, ghi thay đổi task và sự kiện outbox trong cùng transaction rồi commit. Worker gửi sau, thử lại khi lỗi và phía nhận chống trùng bằng event_id. Đổi lại thông báo có thể đến muộn. Đây là thiết kế dự kiến.
