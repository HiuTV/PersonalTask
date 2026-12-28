# Bài 4.2 · Thiết kế dữ liệu Task Service

Sau [thí nghiệm restart](../lesson-01/README.md), ta cần tránh lưu bền cả dữ liệu sai. Học A → B → C → D trong 18 phút. Phần E về chuẩn hóa để sau.

## A · Đọc cấu trúc (3 phút)

Một PostgreSQL cluster có thể chứa nhiều database. Khi kết nối vào database personal_task_lab, ta có thể dùng tên đầy đủ lesson_42.tasks để chọn bảng tasks trong schema lesson_42. Schema là không gian đặt tên, cho phép nhiều nhóm có bảng cùng tên. Quyền truy cập cần cấu hình riêng.

| id | owner_id | title | parent_id | status |
|---:|---|---|---:|---|
| 1 | alice | Check WAN | NULL | todo |
| 2 | alice | Check WAN | NULL | todo |
| 3 | alice | Ping gateway | 1 | todo |

Mỗi dòng (row) là một task. Mỗi cột (column) mô tả một thuộc tính có kiểu dữ liệu. NULL ở parent_id diễn đạt task gốc. Hai dòng đầu cùng tên vẫn là hai task độc lập, theo [hợp đồng](../../phase-03/lesson-01/README.md).

## B · Đọc ràng buộc từ lỗi thật (5 phút)

Chạy từ thư mục gốc bằng lệnh sau. psql kết nối tới lab, đọc [lab.sql](lab.sql) và dừng nếu có lỗi ngoài dự kiến.

```bash
psql -X -d personal_task_lab -f exercises/phase-04/lesson-02/lab.sql
```

Script mở giao dịch, tạo schema và hai bảng, thử ghi rồi ROLLBACK. Khối DO chạy từng ca sai và đối chiếu mã SQLSTATE. Đã kiểm tra schema biến mất sau khi chạy và bảng persistence_demo của bài trước còn một dòng.

| Ca thử đã chạy | Quy tắc | SQLSTATE |
|---|---|---|
| Bỏ title | NOT NULL yêu cầu có giá trị | 23502 |
| Ghi status closed | CHECK chỉ nhận ba trạng thái đã chốt | 23514 |
| Chọn cha 999 | FOREIGN KEY yêu cầu tồn tại dòng được tham chiếu | 23503 |
| Bob chọn cha 1 của Alice | Khóa ngoại yêu cầu khớp cả chủ sở hữu và ID | 23503 |
| Gắn wan lần hai vào task 1 | PRIMARY KEY của cặp task_id và tag cấm trùng | 23505 |

PRIMARY KEY định danh dòng, yêu cầu duy nhất và khác NULL. IDENTITY sinh số tự động. UNIQUE đặt thêm điều kiện duy nhất. Ở đây id đã duy nhất toàn bảng. UNIQUE (owner_id, id) tạo khóa đích cho tham chiếu theo cặp, đổi lại phải duy trì thêm một index. Không đặt UNIQUE trên title vì người dùng được phép tạo hai việc cùng tên.

## C · Thiết kế đề xuất (5 phút)

- tasks lưu nội dung, trạng thái, ưu tiên và thời gian. due_at tùy chọn. deleted_at phục vụ khôi phục. updated_at chỉ được cấp mặc định lúc tạo, khi sửa cần chủ động cập nhật.
- parent_id trỏ về tasks. Khi tạo con, Go cần kiểm tra cha chưa bị xóa mềm, là task gốc và thuộc người dùng hiện tại. Thực hiện kiểm tra và ghi trong giao dịch với cơ chế khóa phù hợp để tránh hai yêu cầu đồng thời phá vỡ quy tắc.
- task_tags lưu mỗi liên kết một dòng. Dữ liệu thử gồm (1, router), (1, wan), (2, wan). Dễ chặn liên kết trùng nhưng khi ghép bảng có thể trả nhiều dòng cho một task. Cần phân trang theo task. Khóa hiện phân biệt chữ hoa thường, cần thống nhất cách chuẩn hóa tag trước khi tích hợp.
- Alice và Bob là danh tính giả. Khi có xác thực, Go lấy owner_id từ danh tính đã xác minh và giới hạn mọi thao tác theo chủ sở hữu, kể cả truy cập tag thông qua task. Khóa ngoại không kiểm soát ai được đọc dữ liệu.

## D · Ranh giới service (5 phút)

Task Service sở hữu tasks và task_tags. Giữ cha và con cùng nơi để có thể kiểm tra và cập nhật trong một giao dịch. Khi tách Notification Service, đề xuất gửi sự kiện qua outbox theo ADR 005. Dịch vụ thông báo quản lý dữ liệu của mình. Tránh để nó sửa trực tiếp bảng tasks vì sẽ bỏ qua quy tắc của Task Service và khiến thay đổi cấu trúc bảng ảnh hưởng đến nhiều dịch vụ.

Ban đầu dùng chung hạ tầng PostgreSQL giúp giảm chi phí vận hành. Khi tách dịch vụ, có thể phân quyền bằng role và schema riêng. Tách máy chủ khi cần cô lập tải hoặc sự cố, đồng thời tính thêm chi phí giám sát, backup và kết nối.

## Hỏi đáp

**Có khóa ngoại thì đã giới hạn được một cấp con chưa?** Trong lab, PostgreSQL nhận Third level có parent_id bằng 3 vì dòng 3 tồn tại và cùng chủ. Khóa ngoại này không xét dòng 3 có cha hay chưa. Go hiện kiểm tra quy tắc một cấp trong bộ nhớ. Khi chuyển sang SQL cần bảo toàn kiểm tra đó.

**Đây có phải migration thật chưa?** Đây là bản thử đã rollback. Go vẫn dùng RAM. Chưa triển khai xác thực, phân quyền service hay outbox.

### Review thiết kế

1. **Bob có thể dùng lại tiêu đề của Alice?** Với UNIQUE (title), PostgreSQL từ chối vì kiểm tra toàn bảng. UNIQUE (owner_id, title) giới hạn trong từng tài khoản. Dự án cho phép cả một người tạo nhiều task cùng tên nên bỏ cả hai ràng buộc này.
2. **Ai cung cấp tên người dùng?** Chọn B. Sau khi tách dịch vụ, nếu nghiệp vụ task cần tên thì gọi API User Service. Nếu chỉ cần hiển thị, BFF có thể lấy tên và ghép vào kết quả để Task Service không phụ thuộc vào User Service cho thao tác đọc task.
3. **Schema riêng có bảo đảm hiệu năng riêng?** Hai schema dùng chung CPU, RAM và I/O. Trong tình huống giả định CPU ở 95%, ưu tiên kiểm tra truy vấn tiêu tốn CPU khi tải thông báo tăng và đối chiếu p95 của Task Service trước và sau khi giảm tải thử. Chưa có bằng chứng thiếu RAM.
