# Giai đoạn 5 · Trình duyệt và API

| Bài | Khi vận hành, cần trả lời được |
|---|---|
| [1 · DOM](lesson-01/README.md) | Đổi nội dung trên trình duyệt có đổi dữ liệu và quyền trên server? |
| [2 · HTML, CSS, JavaScript](lesson-02/README.md) | Lỗi hiển thị chỉ xảy ra trên màn hình hẹp thì kiểm tra gì? |
| [3 · Event loop](lesson-03/README.md) | Vì sao có async mà trang vẫn đứng? Kết quả tìm kiếm cũ có ghi đè kết quả mới? |
| [4 · TypeScript và OpenAPI](lesson-04/README.md) | API trả 200 nhưng thiếu trường thì phát hiện ở đâu? |
| [5 · Fetch và CORS](lesson-05/README.md) | Trình duyệt đã gửi PATCH hay dừng ở OPTIONS? |
| [6 · Cookie và cache](lesson-06/README.md) | Dữ liệu tồn tại trong tab, qua lần mở lại hay được gửi cùng request? |
| [7 · Taskflow](lesson-07/README.md) | Đã ghi thành công nhưng tải lại lỗi thì nên thử lại thao tác nào? |
| [8 · Hiệu năng](lesson-08/README.md) | Giảm request giúp giảm tải ở đâu và người dùng cảm nhận thế nào? |

Hiện tại Chrome tải UI từ Go, gọi API cùng origin và Go làm việc với PostgreSQL. Dữ liệu demo dùng chung một danh tính. Bài sau sẽ thêm Next.js và NestJS BFF. Khi đó cần đo riêng từng chặng trước khi quyết định tăng tài nguyên.
