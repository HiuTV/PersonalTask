# Bài 2 · DNS, tên miền và Cloudflare

Mục tiêu là giải thích cách client tìm IP và phân biệt lỗi phân giải tên với lỗi kết nối hay lỗi HTTP.

| Chọn | Chủ đề | Phút ước tính |
|---|---|---:|
| 1 | Tên miền, subdomain và các phần của URL | 3 |
| 2 | Resolver, cache, TTL và máy chủ có thẩm quyền | 5 |
| 3 | A, AAAA, CNAME và NS | 5 |
| 4 | Thực hành phân giải tên trên WSL | 5 |
| 5 | Cloudflare DNS Only, Proxied và chọn tên cho ứng dụng | 5 |
| 6 | Tùy chọn về MX, TXT, CAA | 5 |

Lộ trình gợi ý từ 1 đến 5. Chưa thay đổi DNS.

## 1. Địa chỉ nào được tra cứu?

Ví dụ giả định http://tasks.example.com:8080/api/health. Khi cần tìm IPv4, client hỏi bản ghi A của tasks.example.com. Port 8080 dùng khi mở TCP. Method GET và path /api/health dùng ở HTTP. Nếu nhập IP trực tiếp, bước tra IP cho tên này không cần thiết.

example.com là tên miền cha trong ví dụ. tasks.example.com là tên miền con. Dấu chấm cuối trong tasks.example.com. biểu thị gốc DNS, giúp viết rõ tên đầy đủ (FQDN). Giữ tên ổn định cho phép đổi IP mà không sửa URL đã lưu. Cache có thể giữ kết quả cũ đến khi hết hạn.

## Quan sát trên WSL

Lệnh getent ahostsv4 example.com hiển thị IPv4 do hệ thống phân giải. resolvectl query example.com báo 192.168.1.1 qua DNS. Đây là địa chỉ riêng, chưa xác định nơi tạo câu trả lời. Không thấy mục example.com trong /etc/hosts. Không suy ra tên miền công khai trỏ đến router hay server đang mở port 8080. Không có dig trong PATH khi kiểm tra.

## Tự kiểm tra

Nếu chỉ đổi port 8080 thành 9090, phần nào của kết nối thay đổi? Có cần đổi bản ghi A không?

## Hỏi đáp · Hai tên cùng IP và port

**Subdomain có kế thừa IP của tên miền cha không?** Không. Bản ghi A của example.com chỉ áp dụng cho đúng tên đó. app.example.com và api.example.com có thể cùng IP, khác IP hoặc không phân giải được. Một bản ghi wildcard phù hợp cũng có thể cung cấp câu trả lời cho tên con.

**Ai chọn port nội bộ?** Với HTTPS, trình duyệt thường gửi tên qua SNI trong lúc bắt tay TLS để proxy chọn chứng chỉ. Sau khi giải mã, reverse proxy có thể chọn backend theo Host của HTTP/1.1 hoặc :authority của HTTP/2. Proxy mở hoặc tái sử dụng kết nối tới backend đã cấu hình. Đổi cổng nội bộ chỉ cần cập nhật đích ở proxy nếu IP công khai và cổng ngoài giữ nguyên.

**Kiểm chứng**. Mô phỏng HTTP trên loopback bằng Python, cùng GET / tới 127.0.0.1:37871. Host app.example.com:37871 được chuyển đến cổng 42157 và trả UI. Host api.example.com:37871 đến cổng 40029 và trả API. Cả hai trả 200. Cổng do hệ điều hành chọn. Thử nghiệm đặt Host trực tiếp, không kiểm tra DNS hay TLS.

## 2. Vì sao router trả lời được tên chưa từng thấy?

DHCP có thể cấp địa chỉ router làm DNS cho PC. Khi ứng dụng dùng DNS hệ thống, máy có thể trả kết quả từ cache. Nếu cần hỏi router, dịch vụ DNS trên router thường tra dữ liệu nội bộ, cache hoặc chuyển truy vấn lên resolver phía trên (forwarder). Một số router tự phân giải đệ quy.

Khi chưa có dữ liệu trong cache và tự phân giải, recursive resolver lần lượt hỏi máy chủ gốc để tìm máy chủ .org, hỏi .org để tìm máy chủ có thẩm quyền cho example.org rồi hỏi máy chủ đó về bản ghi A. Hai bước đầu trả chỉ dẫn. Máy chủ có thẩm quyền (authoritative) trả lời từ dữ liệu vùng mà nó quản lý. Với cache còn hạn có thể bỏ qua nhiều bước.

TTL là thời gian tính bằng giây mà bản ghi có thể được tái sử dụng từ cache theo cơ chế thông thường. Cache có thể bỏ sớm. Hết hạn không buộc client tự kết nối lại. Khi đổi IP, các cache có thời điểm hết hạn khác nhau. Hạ TTL ngay lúc đổi IP không rút ngắn TTL của các bản sao đã lưu trước đó.

### Thực nghiệm chỉ đọc trên WSL2

Chạy resolvectl dns rồi chạy resolvectl query -4 example.org hai lần. Máy chủ DNS mà WSL thấy là 10.255.255.254. Cả hai lần đều nhận 104.20.26.136 và 172.66.157.237. Lần đầu Data from: network (11,8 ms), lần sau Data from: cache (739 µs). Nguồn do công cụ báo xác nhận cache cục bộ. Chưa biết resolver phía trên có dùng cache hay không. Kết quả IP và thời gian có thể thay đổi.

**Tự kiểm tra**. Resolver lưu IP cũ lúc 10:00 với TTL 300 giây. IP tại máy chủ có thẩm quyền đổi lúc 10:02. Nếu cache vẫn giữ bản ghi, lúc 10:03 resolver trả IP nào và còn bao nhiêu giây TTL?

**Đáp án**. Lúc 10:03, resolver vẫn trả 203.0.113.10 và còn 120 giây TTL. Đổi sang 8.8.8.8 không bảo đảm nhận IP mới vì resolver đó cũng có thể còn cache cũ. TTL hết hạn không thay đổi địa chỉ đích của kết nối TCP đang mở.

## 3. A, AAAA, CNAME và NS

Kết quả truy vấn từ WSL2 tại thời điểm học. Chạy resolvectl query -t theo loại và tên trong bảng.

| Loại | Tên | Kết quả | Ý nghĩa |
|---|---|---|---|
| A | example.org | 172.66.157.237, 104.20.26.136 | Địa chỉ IPv4 |
| AAAA | example.org | 2606:4700:10::ac42:9ded, 2606:4700:10::6814:1a88 | Địa chỉ IPv6 |
| CNAME | www.github.com | github.com | Bí danh trỏ tới tên khác |
| NS | example.org | katelyn.ns.cloudflare.com, mitch.ns.cloudflare.com | Máy chủ DNS có thẩm quyền cho vùng |

CNAME giúp theo dõi thay đổi IP của tên đích khi cache được làm mới. Trình duyệt vẫn dùng tên ban đầu cho URL và kiểm tra chứng chỉ HTTPS. Muốn đổi URL hiển thị cần cơ chế như HTTP redirect. NS ở vùng cha dùng để ủy quyền quản lý vùng con.

**Kiểm tra mục 3**. Người học chọn đúng A cho IPv4 tĩnh, CNAME cho hostname của nhà cung cấp và xác định CNAME không đổi URL. Chuyển www sang tên miền gốc trên thanh địa chỉ cần thêm redirect, ví dụ HTTP 301 hoặc 308.

## 5. Cloudflare DNS Only và Proxied

Giả sử A của api.example.com có giá trị 203.0.113.50. Với DNS Only, client nhận IP này và kết nối trực tiếp. Với Proxied, client nhận IP Cloudflare và gửi request đến proxy. Khi cần lấy dữ liệu, proxy dùng kết nối riêng đến máy chủ gốc (origin). Vẫn phải có đường kết nối từ proxy đến origin. Bật proxy không tự đưa server 127.0.0.1:8080 trong WSL ra Internet.

A, AAAA và CNAME có thể bật proxy. Khi kiểm tra bản ghi bật proxy, địa chỉ trả về khác IP gốc là bình thường. Đây là ví dụ theo [tài liệu Cloudflare](https://developers.cloudflare.com/dns/proxy-status/), chưa thử trên domain thật.

**Tự kiểm tra**. Nếu chỉ cần đổi địa chỉ trên thanh URL, bật Proxied cho www có tự thay thế redirect không?

**Tại sao cả hai cách đều không đưa được Go server lên Internet?** Với A trỏ tới 192.168.1.100, Internet công cộng không có tuyến đến địa chỉ riêng đó trong LAN nhà bạn. Với A trỏ tới IP WAN công khai, Cloudflare có thể gửi lưu lượng tới router, nhưng bật Proxied không tạo quy tắc chuyển tiếp trên router. Kể cả khi chuyển tiếp đến Windows, vẫn cần đường tới listener chỉ bind loopback trong WSL. Đây là phân tích tình huống, chưa mở cổng hoặc thay đổi DNS.

## Tổng kết

DNS giúp tìm địa chỉ đích. TTL chi phối thời gian lưu bản ghi và không chuyển kết nối TCP đang mở sang IP mới. A và AAAA cung cấp địa chỉ, CNAME tạo bí danh, NS chỉ ra máy chủ có thẩm quyền. Khi dùng Proxied, client kết nối tới Cloudflare. Origin vẫn cần đường kết nối riêng từ proxy. Bật proxy không tự tạo HTTP redirect.

Đã hoàn thành phần cốt lõi. MX, TXT, CAA và thực hành Tunnel để sau khi cần.
