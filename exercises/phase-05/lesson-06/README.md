# Bài 5.6 · Browser storage, cookie và cache

A–C · Vòng đời và phạm vi cookie (13 phút). D–E · Hai tab và HTTP cache (11 phút). F–G · Phòng vệ và thiết kế dự kiến (10 phút). Tùy chọn đối chiếu DevTools.

## Chạy lại

Từ gốc dự án chạy lệnh sau, mở [trang thử](http://127.0.0.1:8056/demo/) trên laptop và dừng bằng Ctrl+C khi xong.

```bash
python3 exercises/phase-05/lesson-06/server.py
```

[Trang HTML](index.html) và [server Python](server.py) dùng một cờ giả có tuổi thọ 600 giây. Chỉ nghe trên loopback. Không cấp quyền, không đọc mật khẩu hay kết nối PostgreSQL. Dùng cửa sổ riêng để tránh dữ liệu thử cũ. Nút dọn dữ liệu xóa hai khóa mẫu và cookie, chỉ xóa sessionStorage của tab hiện tại.

## A–C · Browser lưu gì và gửi gì?

DOM và biến JS nằm trong bộ nhớ trang. Cookie đi cùng request đủ điều kiện. localStorage và sessionStorage là kho chuỗi mà code tự đọc. HTTP cache lưu phản hồi để tái sử dụng. Chúng phục vụ những mục đích khác nhau.

Server trả Set-Cookie khi bấm tạo dữ liệu. Không đặt Domain nên cookie thuộc chính host 127.0.0.1. Cookie không tách theo port như Web Storage. Path=/demo/ giới hạn đường dẫn gửi cookie, không phải ranh giới phân quyền. Max-Age=600 tính bằng giây. Xóa bằng Max-Age=0 cùng tên và phạm vi. Nếu có cả Expires và Max-Age, Max-Age được ưu tiên. Session cookie có thể được khôi phục cùng phiên browser.

HttpOnly ngăn đọc cookie bằng document.cookie, browser vẫn gửi cookie khi fetch phù hợp. Secure dành cho HTTPS, bài HTTP loopback không đặt cờ này. SameSite xét site, khác origin. Strict hạn chế gửi trong ngữ cảnh khác site, Lax cho phép một số điều hướng cấp cao với method an toàn, None cho phép ngữ cảnh khác site và cần Secure, vẫn chịu chính sách trình duyệt. Xem [MDN Set-Cookie](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Set-Cookie).

## D · Hai tab và logout

1. Tạo mẫu tại A, bấm Mở tab B. Liên kết dùng noopener để tránh sao chép sessionStorage ban đầu từ tab mở nó.
2. So sánh dữ liệu. Chrome trên Windows thấy màu tím ở cả hai tab và nháp WAN chỉ ở A. Server thấy cookie tại /demo/state, không thấy tại /outside. JavaScript không đọc được cookie này.
3. Bấm xóa cookie ở A. B vẫn hiện kết quả cũ cho đến khi bấm Đọc lại. Cookie đã bị xóa và UI chưa cập nhật là hai sự kiện riêng biệt.
4. Trong ứng dụng thật, đồng bộ thay đổi trạng thái đăng nhập qua cơ chế SDK hoặc BroadcastChannel, xóa state riêng tư và kiểm tra lại khi tab hoạt động. Backend phải từ chối quyền không còn hiệu lực. Không gửi token qua thông báo giữa các tab.

localStorage thường tồn tại qua lần mở browser sau tới khi bị xóa. sessionStorage cùng origin gắn với tab và sống qua reload. Xem [MDN sessionStorage](https://developer.mozilla.org/en-US/docs/Web/API/Window/sessionStorage).

## E · HTTP cache

Bỏ chọn Disable cache trong Network, bấm Đọc hai lần rồi đổi phiên bản. Server dùng private, max-age=0, must-revalidate, ETag và HTTP/1.1. Cache thuộc client riêng và phải xác thực lại trước khi dùng bản đã cũ. Dùng một server mới và cache sạch để thấy v1 đầu tiên.

| Lượt | If-None-Match | Phiên bản server | Server trả | fetch nhận |
|---|---|---|---|---|
| 1 | Không có | v1 | 200 có body | 200 v1 |
| 2 | "v1" | v1 | 304 không có body mới | 200 v1 |
| 3 | "v1" | v2 | 200 có body mới | 200 v2 |

[Xem số đo](results.txt). Đây là lần Chrome tự gửi điều kiện và ghép dữ liệu cache. Lần thử với server Python mặc định HTTP/1.0 không có If-None-Match. Khi dùng HTTP/1.1 đã quan sát chuỗi 200, 304, 200. Lab chỉ so một ETag đơn, không triển khai đầy đủ mọi cú pháp điều kiện HTTP.

no-cache cho phép lưu nhưng yêu cầu xác thực lại trước khi dùng. no-store yêu cầu không lưu phản hồi mới, không xóa bản cũ đã lưu. private ngăn cache dùng chung lưu phản hồi. Với tài nguyên tĩnh có tên chứa hash nội dung có thể đặt max-age dài và immutable. HTML nên kiểm tra lại để trỏ đến file phiên bản mới. Xem [MDN HTTP caching](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Caching).

## F–G · Phòng vệ và phạm vi dự án

XSS là mã không tin cậy chạy trong trang. Dùng textContent cho tên task, tránh HTML thô, sanitize khi thật sự cần hiển thị HTML và cân nhắc CSP. HttpOnly vẫn không ngăn mã độc thực hiện hành động dưới phiên người dùng. CSRF lợi dụng thông tin xác thực tự gửi. Với phiên cookie, dùng cơ chế chống CSRF của framework, kiểm tra Origin và token phù hợp cho request đổi dữ liệu, SameSite hỗ trợ thêm. [OWASP lưu trữ phía client](https://cheatsheetseries.owasp.org/cheatsheets/HTML5_Security_Cheat_Sheet.html) và [OWASP CSRF](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html).

Đề xuất lưu tùy chọn giao diện trong localStorage, bản nháp không nhạy cảm trong sessionStorage, trạng thái task chính thức trong PostgreSQL. Khởi đầu dùng no-store với phản hồi riêng tư nhạy cảm. Không tự sao chép token vào localStorage. Giai đoạn 7 thực hành session Go, sau đó chọn mức lưu phiên do [Firebase Auth SDK](https://firebase.google.com/docs/auth/web/auth-state-persistence) quản lý và xác minh ID token tại Go theo ADR 003. Chính sách cache, logout và phiên thật chưa triển khai.

## Hỏi đáp

**Vì sao mở lại browser vẫn đăng nhập?** Có thể do cookie bền vững còn hiệu lực, cơ chế khôi phục phiên hoặc SDK lưu trạng thái đăng nhập. Riêng dòng chữ trên UI không đủ chứng minh backend vẫn chấp nhận phiên.

**Đã deploy nhưng UI cũ?** So sánh URL và hash bundle, Cache-Control, ETag, Age, cache trình duyệt, service worker nếu có, CDN và phiên bản origin. Chỉ xóa cache sau khi ghi nhận bằng chứng để biết tầng nào đang trả bản cũ.

### Đáp án cuối bài

1. Tab B có thể còn DOM cũ. Gọi lại API bảo vệ với phiên cũ trong môi trường kiểm thử và xác nhận không lấy được dữ liệu sau khi thu hồi phiên. Kiểm tra riêng việc xóa dữ liệu nhạy cảm trên màn hình dùng chung.
2. Giữ cache khi điều tra. Đối chiếu URL và hash bundle, HTML, Cache-Control, ETag, Age, service worker và CDN. Chỉ làm mới phạm vi bị sai.
3. Lưu theme và language nếu người dùng muốn. Backend lấy danh tính từ token hoặc phiên đã xác minh và kiểm tra quyền admin. Không dùng role hoặc user_id do client tự khai làm căn cứ cấp quyền.
4. Cookie HttpOnly vẫn được browser gửi khi gọi cùng origin với credentials mặc định và cookie đủ điều kiện về thời hạn, host, path và bảo mật. JavaScript không đọc trực tiếp giá trị.
