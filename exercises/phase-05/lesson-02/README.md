# Bài 5.2 · HTML, CSS, JavaScript và component

A–C đọc cấu trúc và bố cục (9 phút). D–E theo sự kiện và cách tái sử dụng (6 phút). F thử nghiệm (5 phút). Tùy chọn đọc source từng phần.

Mở [index.html](index.html) bằng Chrome hoặc Edge cùng thư mục chứa CSS, JS và SVG. Không cần chạy Go. [Ảnh chụp Chrome](preview.png).

## A · Semantic HTML

Trong [index.html](index.html), header nhận diện ứng dụng, main chứa nội dung chính, section nhóm chức năng, ul và li diễn đạt danh sách. Label gắn tên với checkbox nên bấm vào chữ cũng đổi trạng thái. Button hỗ trợ bàn phím sẵn. Dialog và form giúp nhập task bằng Enter, đóng bằng Escape. Nếu dùng div cho mọi thứ, phải tự bổ sung nhiều hành vi bàn phím và thông tin cho trình đọc màn hình.

## B · Box Model, Flexbox và Grid

Trong [style.css](style.css), mỗi hộp gồm nội dung, khoảng đệm (padding), viền (border) và khoảng ngoài (margin). Với border-box, chiều rộng khai báo 300 px, padding mỗi bên 16 px và viền mỗi bên 1 px thì còn 266 px cho nội dung. Margin nằm ngoài 300 px đó.

Flexbox bố trí tiêu đề và nút theo một trục, đẩy chúng ra hai đầu. Grid chia dòng task thành tên co giãn, ưu tiên 142 px và trạng thái 118 px. Nhờ vậy tên dài xuống dòng mà các cột giữa nhiều task vẫn thẳng hàng.

## C · Responsive

Trên 860 px, bộ lọc và tìm kiếm cùng hàng. Từ 860 px trở xuống, tìm kiếm nằm trên bộ lọc. Từ 620 px trở xuống, tên task chiếm cả hàng, ưu tiên và trạng thái sang hàng dưới. Đây là ngưỡng theo không gian cần cho nội dung. Meta viewport giúp kích thước CSS phù hợp chiều rộng thiết bị. Kiểm tra tiêu đề dài, bàn phím và khả năng chạm khi duyệt trên điện thoại.

## D · Event và state

Trong [app.js](app.js), tasks là dữ liệu mẫu trong RAM của tab. filter và nội dung ô tìm kiếm quyết định tập đang xem. Sự kiện change cập nhật task.status rồi render() tính lại tỷ lệ, bộ đếm, các dòng và thông báo rỗng. Nếu chỉ gạch chữ qua CSS, số liệu và bộ lọc sẽ lệch. onsubmit gọi preventDefault() để tránh trình duyệt tải lại trang và mất dữ liệu tạm. textContent hiển thị tiêu đề như văn bản.

## E · Component

Template row là khuôn cho một dòng. taskRow(task) nhân bản khuôn, gắn dữ liệu và xử lý sự kiện. Một thay đổi ở khuôn áp dụng cho mọi dòng. Đây là cách luyện tư duy component trước React. render() hiện dựng lại toàn bộ tập đang xem, phù hợp ví dụ nhỏ. Danh sách lớn cần đo và cân nhắc cập nhật theo ID hoặc phân trang.

## F · Thử nghiệm và hỏi đáp

Chrome headless trên Windows chạy bản sao trang trong các iframe rộng 320, 390, 768 và 1280 px. Cả bốn đều qua các bước dưới, chưa thử Safari iPhone.

1. Mở trang thấy 2/6 (33%). Lọc Đã xong còn 2 dòng, tiến độ chung vẫn 33%.
2. Bỏ chọn một dòng trong bộ lọc này. Còn 1 dòng và tiến độ là 1/6 (17%).
3. Tìm chuỗi không khớp, xóa bộ lọc. Đổi trạng thái dòng đầu sang done để trở lại 33%.
4. Mở rồi hủy form, thử tên toàn khoảng trắng, sau đó thêm tên dài có chuỗi giống thẻ HTML. Trang từ chối tên trống, hiển thị tên dài như chữ, không tràn ngang và tính 2/7 (29%).

**Tại sao task biến mất khi bỏ chọn?** Nó đã chuyển về todo và không còn khớp bộ lọc done. Xem Tất cả để tìm lại. Trạng thái in_progress có thể chọn từ menu.

**Đã lưu vào PostgreSQL chưa?** Trang này không gọi API. Tải lại sẽ khởi tạo lại sáu task mẫu. Khi kết nối API phân trang, số liệu toàn bộ cần lấy từ nguồn tổng hợp phù hợp thay vì chỉ đếm một trang.

### Thảo luận cuối bài

1. **Tiến độ toàn bộ** nên do backend tổng hợp trên tất cả task chưa xóa của người dùng, trước khi phân trang. Trả done và total cùng một truy vấn để UI tính tỷ lệ. Nếu total bằng 0, hiển thị trạng thái chưa có việc. API hiện có total theo bộ lọc, chưa có thống kê chung riêng.
2. **Tràn ngang** cần xác định phần tử có chiều rộng vượt viewport. Kiểm tra width, min-width, padding, nội dung dài và media query tại đúng kích thước lỗi. Tránh che nội dung bằng overflow-x: hidden khi chưa rõ nguyên nhân.
3. **Debounce** đặt lại bộ hẹn giờ sau mỗi lần nhập. Chrome headless với thời gian ảo, ngưỡng 300 ms và từ Router cho 1 lần gọi khi gõ cách nhau 100 ms, 6 lần khi cách nhau 400 ms. Đây là mô phỏng callback, chưa gửi HTTP. Trang mẫu vẫn lọc tại chỗ mỗi lần nhập.
