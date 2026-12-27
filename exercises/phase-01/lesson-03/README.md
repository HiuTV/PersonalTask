# Bài 3 · HTTPS, TLS và chứng chỉ

Mục tiêu là giải thích cách trình duyệt kiểm tra danh tính máy chủ trước khi gửi dữ liệu đăng nhập. Dùng api.hiutinmin.space làm tên ví dụ. Chưa cấu hình dịch vụ này.

| Mục | Nội dung | Phút dự kiến |
|---|---|---:|
| 1 | HTTP và HTTPS khi đăng nhập router | 3 |
| 2 | Chứng chỉ, CA, tên miền và thời hạn | 5 |
| 3 | TLS handshake và SNI | 5 |
| 4 | Đọc chứng chỉ thực tế bằng OpenSSL | 5 |
| 5 | Tùy chọn · Hai chặng TLS qua Cloudflare | 5 |

Lộ trình gợi ý 1 → 2 → 3 → 4. Chưa chạy thực nghiệm TLS.

Câu hỏi mở đầu. DNS đã trả về IP và TCP đã kết nối được tới cổng 443. Browser dựa vào đâu để biết máy chủ có quyền đại diện cho api.hiutinmin.space?

## 1. Đăng nhập router qua HTTP và HTTPS

POST đưa dữ liệu vào body. Trong thử nghiệm HTTP/1.1 trên loopback, client Python gửi dữ liệu giả và phía nhận đọc trực tiếp từ socket TCP. Kết quả sau khi bỏ header:

```text
POST /login HTTP/1.1
username=demo&password=FAKE_ONLY
```

Server thử nghiệm trả 204 cố định, không xác thực tài khoản. Đây là đọc socket tại đầu nhận, chưa bắt gói hay chạy TLS.

Với HTTPS qua TCP, TLS nằm giữa HTTP và TCP. Khi client xác minh đúng chứng chỉ và bắt tay thành công, TLS xác thực máy chủ, giữ bí mật và phát hiện sửa đổi dữ liệu truyền. Người quan sát đường truyền vẫn thấy IP, port, kích thước gói và thời điểm gửi. Trình duyệt hiển thị nội dung trong DevTools vì nó là một đầu của kênh TLS. Tham khảo [RFC 8446, mục 1](https://www.rfc-editor.org/rfc/rfc8446.html#section-1).

**Dự đoán**. Nếu có TLS nhưng browser cảnh báo tên trên chứng chỉ không khớp với tên đang truy cập, có nên nhập mật khẩu không?

## 2. Chứng chỉ và chuỗi tin cậy

**Client cần cài chứng chỉ nào?** Trong HTTPS thông thường, router gửi chứng chỉ máy chủ và các chứng chỉ trung gian cần thiết. Trình duyệt dựa vào kho tin cậy của trình duyệt hoặc hệ điều hành để kiểm tra chuỗi chữ ký tới một gốc đã tin cậy. Không cần cài sẵn chứng chỉ riêng của từng website. Chứng chỉ client dùng cho trường hợp riêng như mTLS.

**Vì sao router báo ERR_CERT_AUTHORITY_INVALID?** Trình duyệt không xác lập được chuỗi tin cậy. Router có thể dùng chứng chỉ tự ký chưa được tin cậy. Nếu tiếp tục, dữ liệu có thể vẫn mã hóa nhưng chưa xác minh đúng router. Không nhập mật khẩu khi chưa xác minh. Kiểm tra thời hạn và tên là các bước riêng. Truy cập bằng IP cần SAN loại IP khớp địa chỉ.

**Dùng chung cho api và admin?** Chỉ xét phạm vi tên, SAN chỉ có api.hiutinmin.space không bao phủ admin.hiutinmin.space. Có thể liệt kê cả hai hoặc dùng *.hiutinmin.space. Dấu * khớp đúng một nhãn, không gồm tên miền gốc hay api.dev.hiutinmin.space.

Tham khảo [RFC 5280 mục 6](https://www.rfc-editor.org/rfc/rfc5280.html#section-6) và [RFC 9525 mục 6](https://www.rfc-editor.org/rfc/rfc9525.html#section-6).

### Kiểm chứng ba câu cuối mục 2

OpenSSL x509 -checkhost và -checkip trên chứng chỉ tự ký tạm có SAN hiutinmin.space và *.hiutinmin.space cho kết quả khớp tên gốc và api.hiutinmin.space. dev.api.hiutinmin.space có hai nhãn trước tên gốc nên không khớp. 203.0.113.10 thiếu SAN loại IP. Chỉ kiểm tra tên cục bộ, không xác minh chứng chỉ đang triển khai. Đã xóa khóa và chứng chỉ thử nghiệm.

Đồng hồ client trước Not Before khiến chứng chỉ bị coi là chưa có hiệu lực. Sau Not After mới là hết hạn. Router thiếu đồng hồ thời gian thực có thể gặp lỗi này trước khi đồng bộ giờ sau khi khởi động.

## 3. SNI và bằng chứng sở hữu khóa trong TLS 1.3

Trong bắt tay đầy đủ dùng chứng chỉ, ClientHello thường mang SNI để server chọn đúng chứng chỉ. Server gửi chứng chỉ và dùng private key ký dữ liệu gắn với phiên bắt tay trong CertificateVerify. Browser dùng public key trong chứng chỉ để kiểm tra. Sao chép chứng chỉ không cung cấp private key. Khóa lưu lượng dùng để bảo vệ HTTP được dẫn xuất riêng. Xem [RFC 8446 mục 4.4.3](https://www.rfc-editor.org/rfc/rfc8446.html#section-4.4.3).

**Hỏi đáp**. Reverse proxy chọn chứng chỉ theo SNI trong ClientHello trước khi nhận HTTP Host. TLS dùng mã hóa đối xứng cho dữ liệu lớn. Chứng chỉ công khai có thể chia sẻ, còn khóa riêng cần giữ bí mật.

## 4. Thực nghiệm OpenSSL trên WSL2

Ngày 27/12/2026, resolvectl query -t NS hiutinmin.space trả dolly.ns.cloudflare.com và junade.ns.cloudflare.com. Truy vấn A và AAAA ở tên miền gốc không trả bản ghi. OpenSSL báo No address associated with hostname trước khi bắt tay. Chưa xác định trạng thái chứng chỉ của tên này.

Dùng example.org để quan sát một kết nối thành công.

```bash
openssl s_client -connect example.org:443 -servername example.org -verify_hostname example.org -verify_return_error </dev/null | openssl x509 -noout -subject -issuer -dates -ext subjectAltName
```

-connect chọn đích, -servername gửi SNI, -verify_hostname kiểm tra tên, -verify_return_error dừng khi xác minh thất bại. Bỏ phần từ dấu | để xem cả phiên bản TLS và cipher.

Kết quả phiên đo TLSv1.3, TLS_AES_256_GCM_SHA384, Verify return code 0 (ok). Issuer là Cloudflare TLS Issuing ECC CA 3. SAN gồm example.org và *.example.org. Hiệu lực từ 24/11/2026 đến 22/02/2027 theo UTC. Chứng chỉ có thể được gia hạn sau thời điểm đo.

## 5. Hai chặng TLS khi Cloudflare bật Proxied

Xét HTTPS tới api.hiutinmin.space trên cổng 443 khi Cloudflare cần chuyển request tới origin. Browser kiểm tra chứng chỉ của Cloudflare. Cloudflare giải mã HTTP rồi thiết lập hoặc tái sử dụng kết nối riêng đến origin. Browser không kiểm tra trực tiếp chứng chỉ origin.

| Chế độ | Cloudflare đến origin với request HTTPS | Xác minh chứng chỉ origin |
|---|---|---|
| [Flexible](https://developers.cloudflare.com/ssl/origin-configuration/ssl-modes/flexible/) | HTTP | Không có TLS |
| [Full](https://developers.cloudflare.com/ssl/origin-configuration/ssl-modes/full/) | HTTPS | Không |
| [Full (strict)](https://developers.cloudflare.com/ssl/origin-configuration/ssl-modes/full-strict/) | HTTPS | Kiểm tra thời hạn, CA tin cậy và tên phù hợp |

Đề xuất Full (strict) khi origin đáp ứng điều kiện, kèm chuyển hướng HTTP sang HTTPS ở Cloudflare. Nếu trình duyệt gửi HTTP, mặc định Full và Full (strict) cũng có thể dùng HTTP đến origin. Flexible có thể gây vòng lặp nếu origin luôn chuyển HTTP sang HTTPS. Đây là mô hình minh họa, chưa cấu hình domain.

**Tự kiểm tra**. Với Full (strict), nếu chứng chỉ phía Cloudflare còn hạn nhưng chứng chỉ origin hết hạn, bên nào phát hiện lỗi? Vì sao browser có thể nhận HTTP 526 qua HTTPS?

**Đáp án cuối mục 5**. Flexible chỉ bảo vệ chặng đầu với HTTPS trên cổng 443. Full (strict) cho phép Cloudflare phát hiện chứng chỉ origin hết hạn và trả HTTP 526 qua kết nối HTTPS vẫn hợp lệ với browser. Khi chuyển sang DNS Only, nếu DNS trả IP origin và TCP kết nối được, browser trực tiếp kiểm tra chứng chỉ. Cloudflare Origin CA thường không nằm trong kho tin cậy của browser nên có thể xuất hiện cảnh báo CA không được tin cậy. Xem [Cloudflare Origin CA](https://developers.cloudflare.com/ssl/origin-configuration/origin-ca/).

## Tổng kết

SNI giúp chọn chứng chỉ. Client kiểm tra chuỗi tin cậy, thời hạn và SAN, đồng thời kiểm tra bằng chứng sở hữu khóa trong TLS 1.3. Với Cloudflare Proxied, phải xét riêng từng chặng TLS. Đã tổng kết phần cốt lõi và chuyển sang [Bài 4](../lesson-04/README.md).
