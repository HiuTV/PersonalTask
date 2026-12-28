# Bài 5.5 · Fetch, Network và CORS

1. Xác định origin và đọc GET (5 phút).
2. Đối chiếu OPTIONS với PATCH (7 phút).
3. Chẩn đoán lỗi bằng DevTools và log Go (8 phút).

Phần cốt lõi là phân biệt request đã đến server với việc JavaScript có đọc được response hay không. Tùy chọn chạy lại lab bằng hai terminal từ gốc dự án.

```bash
cd backend
go run ./cmd/corslab
```

```bash
python3 -m http.server 8055 --bind 127.0.0.1 --directory exercises/phase-05/lesson-05
```

Mở [giao diện thử nghiệm](http://127.0.0.1:8055/), chọn Network → All để thấy cả preflight, bật Preserve log rồi bấm Chạy tuần tự 5 bước. Dừng hai server bằng Ctrl+C. Chạy lại Go để khởi tạo lại dữ liệu. Mở file trực tiếp hoặc dùng localhost thay 127.0.0.1 sẽ đổi origin.

## Từ địa chỉ đến chính sách trình duyệt

Origin gồm giao thức, hostname và cổng hiệu lực. UI dùng HTTP tại 127.0.0.1 cổng 8055, Go dùng cùng địa chỉ cổng 8085 nên khác origin. Hai path khác nhau trên cùng origin vẫn là cùng origin. CORS là cơ chế trình duyệt dùng để kiểm tra quyền chia sẻ phản hồi qua origin theo header server trả về. Xem [MDN CORS](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/CORS).

[Go lab](../../../backend/cmd/corslab/main.go) dùng chung HTTP handler của dự án và một task trong RAM. /plain chuyển thẳng tới handler. /cors thêm middleware chỉ cấp quyền cho http://127.0.0.1:8055. StripPrefix đưa cả hai về cùng route /api/tasks/{id}. Lab tách riêng khỏi backend PostgreSQL cổng 8080.

## Kết quả đã quan sát

[Chrome và log Go](results.txt) ghi một lượt headless Windows tới WSL. Đường dẫn và số thứ tự thể hiện trong [app.js](app.js).

| Bước | Go nhận | JavaScript đọc |
|---|---|---|
| 1. GET plain | GET 200 | TypeError, Failed to fetch |
| 2. PATCH plain | OPTIONS 405, không có PATCH | TypeError, Failed to fetch |
| 3. GET cors | GET 200 | todo |
| 4. PATCH cors | OPTIONS 204 rồi PATCH 200 | done |
| 5. GET cors ID 999 | GET 404 | task_not_found |

Ba request ID đọc được đều khớp log. Dòng GET cuối trong log là kiểm tra bổ sung bằng curl với Origin cổng 8056, server trả 200 nhưng không có Access-Control-Allow-Origin. curl không thi hành CORS như JavaScript trong browser.

## Đọc code và header

GET ở đây không thêm header cần preflight. Browser gửi thẳng GET rồi chặn JavaScript đọc nếu thiếu Access-Control-Allow-Origin. Với PATCH JSON, browser gửi OPTIONS có Origin, Access-Control-Request-Method và Access-Control-Request-Headers. Handler gốc trả 405. Middleware thử nghiệm cho phép GET, PATCH và Content-Type rồi trả 204. Chỉ mã 204 là chưa đủ, header phải phù hợp. Access-Control-Max-Age đặt 0 để dễ quan sát lại preflight.

Access-Control-Allow-Headers cho phép header yêu cầu. Access-Control-Expose-Headers cho phép JavaScript đọc header phản hồi tùy chỉnh X-Request-ID. Vary: Origin giúp cache phân biệt các phản hồi phụ thuộc Origin. Middleware chạy trước handler nên cả 404 cũng có header CORS phù hợp.

Hàm probe() dùng await fetch, đọc JSON rồi dựa vào response.ok để chọn dữ liệu hoặc mã lỗi. Cả API thành công và lỗi HTTP trong lab đều trả JSON. Với 204 không có body thì bỏ qua bước đọc JSON. Lỗi mạng hay CORS có thể khiến fetch reject. Lỗi parse cũng có thể vào catch. Xem [MDN Fetch](https://developer.mozilla.org/en-US/docs/Web/API/Fetch_API/Using_Fetch).

## Hỏi đáp vận hành

**curl thành công nhưng UI báo lỗi thì làm gì?** Đối chiếu URL, origin, request method, preflight và response headers. Kiểm tra Console, log gateway và Go. Nếu OPTIONS lỗi, sửa đúng tầng trả OPTIONS. Nếu GET đã thành công, xem header trên phản hồi thật.

**Có thể dùng CORS để phân quyền tài khoản?** Không. Một số yêu cầu vẫn tới server và client ngoài trình duyệt không bị browser giới hạn. Go phải xác thực và kiểm tra quyền. mode no-cors khiến JavaScript không đọc được JSON cross-origin và không hỗ trợ PATCH.

**Khi có BFF thì sao?** Nếu UI và /api được reverse proxy trên cùng origin, browser có thể gọi đường dẫn tương đối. NestJS gọi Go phía server không chịu CORS của trình duyệt. Vẫn phải xác thực giữa các dịch vụ.

### Thảo luận cuối bài

1. GET 200 nhưng fetch lỗi dù Postman thành công thì ưu tiên đối chiếu Origin với Access-Control-Allow-Origin trên phản hồi thực tế và xem Console. Riêng Failed to fetch chưa đủ kết luận CORS.
2. Khi OPTIONS 405 và không có DELETE, thao tác này chưa gửi lệnh xóa. Trình duyệt tự gửi preflight. Tìm tầng trả 405 để sửa cấu hình proxy, gateway hoặc backend. Nếu cho phép xóa từ origin đó, kiểm tra phản hồi 2xx, đúng origin, method DELETE và các header được yêu cầu. Xác thực và phân quyền trên DELETE thật. Lab đã đo PATCH, DELETE là tình huống suy luận.
3. CORS không thay thế xác thực và phân quyền. Client ngoài browser vẫn có thể gọi API.
4. Đã chọn B và ghi ADR 006 cho cùng origin, định tuyến /api đến NestJS qua reverse proxy.
