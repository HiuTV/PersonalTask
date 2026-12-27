# Quản lý công việc cá nhân

Mục tiêu dài hạn là hiểu từng lớp của ứng dụng web từ trình duyệt đến cơ sở dữ liệu và triển khai. Xem AGENTS.md để biết lộ trình và PROGRESS.md để tiếp tục học.

## Giai đoạn 1 – Bài 1. Một vòng HTTP

Client (trình duyệt hoặc curl) → HTTP request → Node.js → HTTP response → client.

Trong http://127.0.0.1:3000/api/health, HTTP là giao thức, 127.0.0.1 trỏ về máy đang chạy client, 3000 là cổng và /api/health là đường dẫn. Server tự tạo dữ liệu mẫu. Chưa cần database hay Express.

### Thực hành trong Ubuntu WSL2

Giải nén vào ~/projects nếu thư mục web-learning chưa tồn tại. Nếu đã có dự án, giải nén riêng để tránh ghi đè. Mở terminal trong thư mục chứa server.js.

```bash
pwd
node -v
npm -v
git --version
node server.js
```

pwd cho biết thư mục hiện tại. Ba lệnh kế tiếp kiểm tra phiên bản. Nếu thiếu công cụ, dừng và báo lỗi để cùng xử lý. Lệnh cuối chạy server cho đến khi bấm Ctrl+C. Sau mỗi lần sửa mã, dừng và chạy lại.

Khi khởi tạo, npm init -y tạo package.json theo mặc định. Mẫu đã có sẵn tệp này với main trỏ đến server.js và script start để chạy bằng npm start. Không cần npm install.

### Đọc server.js theo thứ tự thực thi

1. require nạp mô-đun HTTP tích hợp theo chuẩn CommonJS.
2. createServer đăng ký hàm xử lý. listen mở cổng trên địa chỉ nội bộ. Mỗi yêu cầu mới khiến Node gọi hàm với req chứa thông tin đầu vào và res dùng để gửi phản hồi.
3. new URL dùng địa chỉ gốc để phân tích URL tương đối. pathname lấy đường dẫn, bỏ phần truy vấn như ?x=1. console.log in phương thức và đường dẫn ở terminal server.
4. if chọn nhánh theo đường dẫn. writeHead đặt mã trạng thái và header Content-Type cho client biết cách đọc nội dung.
5. JSON.stringify chuyển đối tượng JavaScript thành chuỗi JSON. end kết thúc phản hồi. return thoát hàm để tránh gửi thêm phản hồi 404.

### Quan sát

Mở http://127.0.0.1:3000/ rồi F12 → Network. Tải lại trang, chọn yêu cầu đầu tiên, xem Headers và Response. Bấm Check backend và so sánh yêu cầu mới. Đối chiếu với log server.

Trong terminal thứ hai chạy từng lệnh. Tùy chọn -i hiện cả dòng trạng thái và header cùng nội dung. -X POST đổi phương thức mặc định GET thành POST.

```bash
curl -i http://127.0.0.1:3000/
curl -i http://127.0.0.1:3000/api/health
curl -i http://127.0.0.1:3000/missing
curl -i -X POST http://127.0.0.1:3000/api/health
```

Kỳ vọng lần lượt là 200 HTML, 200 JSON, 404 văn bản và 200 JSON. Mã 404 cho thấy server đã nhận và trả lời yêu cầu.

### Bài tập sau khi đối chiếu kết quả

- Đổi message, khởi động lại và xác nhận nội dung thay đổi.
- Thêm GET /api/info trả JSON gồm name, version và environment.
- Giải thích vì sao POST vẫn thành công. Sau đó giới hạn các đường dẫn đã biết cho GET, trả 405 và header Allow với giá trị GET khi phương thức sai. Kiểm tra lại cả GET, POST và đường dẫn lạ.
