# Bài 5.1 · Trình duyệt biến HTML thành giao diện thế nào?

1. HTML và DOM (3 phút).
2. CSS, bố cục và cách vẽ (3 phút).
3. Thay đổi trạng thái, tải lại và đối chiếu (4 phút).

Mở [index.html](index.html) bằng trình duyệt. Trang tự chứa, dùng dữ liệu mẫu. Đánh dấu Kiểm tra WAN rồi bấm Tải lại trang. Phần DevTools bên dưới là tùy chọn.

## 1. HTML và DOM

Giống trang quản trị router, màn hình có thể đổi trước khi cấu hình được lưu. Trong bài này Chrome đọc file HTML local. Với một website qua HTTP, trình duyệt thường nhận HTML từ server. Trình phân tích HTML tạo cây đối tượng DOM trong bộ nhớ. Mã JavaScript có thể đọc và sửa cây đang sống này.

Trong file, main chứa article. Bên trong article có label với checkbox và tên task, section chứa hai ô so sánh và button tải lại. Thuộc tính data-status ban đầu là todo. Ô trái là giá trị JavaScript sao chép lúc khởi tạo, không phải thao tác đọc lại file mỗi khi bấm.

## 2. Từ cây đến điểm ảnh

Trình duyệt phân tích CSS, xác định kiểu áp dụng cho phần tử, tính vị trí và kích thước (layout), ghi nhận nội dung cần vẽ (paint) rồi tổng hợp các lớp để hiển thị (compositing). Đây là mô hình giản lược. Khi một thuộc tính đổi, trình duyệt có thể bỏ qua những bước không cần thiết.

CSS dùng grid hai cột cho section. Khi chiều rộng tối đa 540 px, media query chuyển sang một cột. Quy tắc article[data-status="done"] strong gạch tên task khi thuộc tính khớp. CSS quyết định biểu hiện, JavaScript cập nhật trạng thái.

## 3. Đọc luồng xử lý

Sự kiện change gọi render(). Hàm đọc checkbox.checked, ghi card.dataset.status rồi cập nhật textContent của ô bên phải. Nút tải lại gọi location.reload(). Mã khởi tạo chủ động bỏ chọn checkbox mỗi lần trang chạy. Không có fetch, localStorage hay lệnh ghi xuống PostgreSQL.

| Bước | Giá trị ban đầu | DOM hiện tại | Kiểu chữ |
|---|---|---|---|
| Mở | todo | todo | Bình thường |
| Đánh dấu | todo | done | Gạch ngang |
| Tải lại | todo | todo | Bình thường |

Đã chạy bằng Chrome headless trên Windows với bản sao gắn mã đo tạm, dùng click() và đọc getComputedStyle. Hai chiều rộng viewport thực tế là 500 và 1.064 px, vùng so sánh cao tương ứng khoảng 192 và 90 px. Không có tràn ngang ở hai kích thước này. Chưa kiểm tra trên iPhone.

## Hỏi đáp và DevTools

**Vì sao tải lại mất thay đổi dù backend đã dùng PostgreSQL?** Trang này chưa gọi API. Trong giao diện thật, cần gửi PATCH, kiểm tra phản hồi và đọc lại trạng thái đã lưu qua GET. Nếu cập nhật UI trước khi có phản hồi, cần xử lý khi ghi thất bại.

**Kiểm tra ở đâu?** Trong Chrome, View Page Source cho thấy HTML ban đầu. Elements cho thấy article đổi data-status. Computed cho thấy text-decoration-line của strong. Network lọc Fetch/XHR để tìm request lưu khi bấm. Tải lại trang là thao tác riêng với request cập nhật task.

### Thảo luận cuối bài

1. **Sửa DOM có cấp quyền Admin?** Không. JavaScript có thể gửi yêu cầu đổi role. Backend phải xác thực người gọi và kiểm tra người đó có quyền gán role cụ thể cho tài khoản đích trên từng yêu cầu. Người dùng thường tự yêu cầu lên Admin sẽ nhận 403 nếu đã đăng nhập và API phân quyền đúng. Đây là thiết kế tương lai. Backend hiện dùng local-demo và chưa có API đổi role. Xem [OWASP về kiểm soát quyền](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html).
2. **Done trở lại Todo sau khi tải lại?** Trong Network bật Preserve log, kiểm tra PATCH đúng ID, payload, mã HTTP và nội dung. So với GET cùng ID sau reload. Nếu GET trả done mà UI hiện todo, kiểm tra state và render. Nếu GET trả todo, đối chiếu request ID với log, commit, dữ liệu đã lưu và nguồn đọc. Trang mẫu chỉ gọi render() và chủ động bỏ chọn checkbox lúc tải lại.
3. **Danh sách 10.000 task bị giật?** Dùng Performance ghi lúc mở trang và cuộn. Xem tác vụ JavaScript dài, số node DOM, Layout và Paint. So cùng dữ liệu trước và sau khi phân trang hoặc chỉ dựng các dòng gần vùng nhìn thấy. Đo thời gian tới khi tương tác được và số khung hình bị trễ. Kiểm tra cả số request vì API hiện giới hạn 100 task mỗi trang.
