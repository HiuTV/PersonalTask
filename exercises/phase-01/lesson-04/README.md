# Bài 4 · Theo dấu một request từ trình duyệt đến backend

| Mục | Nội dung | Phút |
|---|---|---:|
| 1 | Theo dấu một lần bấm liên kết | 3 |
| 2 | Đọc thời gian curl | 3 |
| 3 | Khoanh vùng lỗi | 3 |
| 4 | Đối chiếu DevTools trên laptop, thực hành sau | 5 |

Lộ trình trên điện thoại gồm mục 1–3.

## 1. Từ URL đến handler

Ví dụ giả định cho kết nối HTTP/1.1 mới tới https://api.hiutinmin.space/api/health khi bật Proxied. DNS tìm IP Cloudflare. TCP mở kết nối đến 443. TLS dùng SNI, browser xác minh chứng chỉ. Browser gửi GET với Host và path trong kênh TLS. Nếu chuyển tiếp, Cloudflare kết nối riêng tới origin. Trong thiết kế dự kiến NestJS có thể gọi Go. Go chọn handler theo method và path, ghi status, header và body. Browser mở URL trực tiếp sẽ hiển thị JSON. Nếu trang dùng fetch, JavaScript phải đọc kết quả rồi cập nhật giao diện.

Bài 1 hiện chỉ chạy Go local. Mở / rồi bấm liên kết tạo hai GET riêng. Với IP loopback và HTTP thuần, không cần phân giải tên hoặc TLS. Có thể tái sử dụng TCP.

## 2. Thực nghiệm WSL2 ngày 27/12/2026

```bash
curl --noproxy '*' --http1.1 -sS --max-time 10 -o /dev/null \
  -w 'ip=%{remote_ip} dns=%{time_namelookup} tcp=%{time_connect} tls=%{time_appconnect} first=%{time_starttransfer} end=%{time_total} verify=%{ssl_verify_result} code=%{http_code} type=%{content_type}\n' https://example.org/
```

Gửi GET trực tiếp qua HTTP/1.1, bỏ phần hiển thị body nhưng vẫn tải dữ liệu, rồi in mốc thời gian theo giây từ đầu lệnh. Kết quả 172.66.157.237, verify 0, HTTP 200, text/html; charset=utf-8.

| Mốc | Cộng dồn (ms) | Chênh lệch (ms) |
|---|---:|---:|
| Tra tên xong | 7,789 | 7,789 |
| TCP kết nối | 30,485 | 22,696 |
| TLS hoàn tất | 71,115 | 40,630 |
| Byte phản hồi đầu | 116,950 | 45,835 |
| Tải xong | 116,998 | 0,048 |

Khoảng từ khi TLS xong tới byte đầu bao gồm cả truyền request, thời gian chờ xử lý và mạng chiều về. Cần log hoặc tracing để tách thời gian từng service. Đây là một mẫu đo của example.org, không đo thời gian render hay backend dự án.

## 3. Khoanh vùng lỗi

Nếu không phân giải được tên, kiểm tra DNS trước. Nếu TCP bị từ chối, kiểm tra cổng và listener. Nếu chứng chỉ sai tên, đối chiếu SAN. Với HTTP 404, xác định thành phần nào trả lời bằng cách so log tại proxy và ứng dụng.

**Tự kiểm tra**. Client nhận 404 qua HTTPS nhưng không thấy log ở Go. Có chắc request đã tới Go không? Bạn sẽ kiểm tra ở đâu tiếp?

## 4. DevTools

Chưa thực hiện. Xem hướng dẫn tại [Bài 1, mục 3](../lesson-01/README.md).

## 5. Giải đáp cuối giai đoạn

- **404, Go không có log.** Kiểm tra route có ích. Trong main.go Bài 1, handler ghi log trước switch nên cả path lạ cũng có log. Kiểm tra đúng tiến trình và nguồn log, rồi đối chiếu method, path, thời điểm và request ID nếu có tại gateway. Xác định gateway tự trả 404 hay đã chuyển request đến đâu.
- **TTFB 5,060 giây, TLS xong lúc 0,060 giây.** Khoảng chờ sau TLS là 5 giây, tải phần còn lại mất 40 ms. Ưu tiên xem thời gian gateway chờ upstream, log ứng dụng và truy vấn DB. Chưa loại trừ độ trễ mạng sau bắt tay. Các số liệu này thuộc tình huống giả định.
- **200, JSON đúng nhưng UI trống.** Kiểm tra Console, cách JavaScript đọc JSON, cập nhật state và điều kiện render. Có thể có response trong Network nhưng JavaScript bị chặn đọc do CORS.
