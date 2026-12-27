# Tổng kết Giai đoạn 3 · Task Service trong RAM

| Bài | Quyết định vận hành |
|---|---|
| [1 · Hợp đồng API](lesson-01/README.md) | Chốt hành vi, dữ liệu và lỗi để UI và backend hiểu giống nhau. |
| [2 · Nghiệp vụ](lesson-02/README.md) | Chỉ hoàn thành cha khi các con đã xong. Mở lại con thì tự mở lại cha. |
| [3 · CRUD](lesson-03/README.md) | Kiểm tra và ghi dưới cùng khóa để tránh xóa cha đồng thời với tạo con. Khóa chỉ bảo vệ một tiến trình. |
| [4 · Xử lý lỗi](lesson-04/README.md) | Dùng mã lỗi và request ID để đối chiếu phản hồi với log. Kiểm tra Content-Type khi gặp 415. |
| [5 · Danh sách](lesson-05/README.md) | Đo trước khi tăng CPU. Với 100.000 task, trả 20 dòng vẫn mất khoảng 43 ms ở tầng List. |

Đã kiểm tra build, vet và test với Race Detector. [Backend](../../backend/README.md) dùng dữ liệu mẫu trên loopback, chưa xác thực. Mỗi instance có một kho riêng và mất task khi dừng. Bước tiếp theo là thử lưu bền vững bằng PostgreSQL local trước khi tích hợp Go.
