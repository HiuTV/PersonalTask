# Bài 5.8 · Đo và debug frontend Taskflow

Bài 8/8 · 35 phút. Đề xuất học 1, 2, 3, 5, 6 trước. Mục 4 dành cho lúc nghi ngờ CPU hoặc RAM.

1. Network Waterfall · 4 phút
2. Tách thời gian mạng và server · 4 phút
3. Core Web Vitals · 5 phút
4. Performance và Memory · 6 phút, tùy chọn
5. Thí nghiệm 10.000 task · 12 phút
6. Duyệt đề xuất của AI · 4 phút

## 1. Nhìn theo một thao tác

Mở [Taskflow](http://127.0.0.1:8080/), F12 → Network → Fetch/XHR. Tải lại rồi bấm Cần làm. Xem Name, Status, Initiator, Waterfall. Bấm vào từng dòng để đọc Timing và Response.

Lần mở đầu cần GET danh sách và GET tiến độ chung. Giống trang quản lý router, khi chuyển trang danh sách DHCP, tổng số thiết bị toàn mạng vẫn có thể giữ nguyên. Hãy đọc tham số của từng API. Chỉ danh sách nhận bộ lọc. Bản mới trong vòng 30 giây thường chỉ gọi GET danh sách khi đổi bộ lọc.

## 2. Vì sao giảm một nửa request mà không nhanh gấp đôi?

Hai GET bắt đầu song song. Nếu danh sách mất 160 ms và summary mất 150 ms, Promise.all cần khoảng 160 ms trước khi render. Bỏ summary vẫn phải chờ danh sách. Nếu summary mất 600 ms, lợi ích sẽ khác.

- Queueing là thời gian chờ trước khi gửi. DNS tìm IP, TCP mở kết nối, TLS thiết lập kênh HTTPS. Dùng IP loopback HTTP không đo được DNS và TLS của domain thật. Kết nối tái sử dụng cũng có thể bỏ qua các bước.
- Waiting for server response gồm thời gian truyền và thời gian server xử lý đến byte đầu. Lab tính gần đúng bằng responseStart trừ requestStart. Muốn quy trách nhiệm cho SQL cần đối chiếu log Go, thời gian chờ connection và truy vấn.
- Content Download là lúc nhận phần còn lại. Nếu response đã xong mà trang vẫn đơ, mở Performance xem parse JSON, JavaScript, layout và paint.

## 3. Trải nghiệm người dùng

Theo [Google Web Vitals](https://web.dev/articles/vitals), đánh giá ở phân vị 75 của lượt truy cập thật, tách mobile và desktop.

| Chỉ số | Câu hỏi | Mức tốt |
|---|---|---|
| LCP | Khối nội dung lớn nhất trong vùng nhìn thấy xuất hiện lúc nào? | ≤ 2,5 s |
| INP | Sau tương tác, bao lâu mới có lần vẽ phản hồi tiếp theo? | ≤ 200 ms |
| CLS | Nội dung bất ngờ dịch chuyển bao nhiêu? | ≤ 0,1 |

Nút bấm hiện trạng thái đang tải ngay vẫn có thể cho INP tốt dù dữ liệu mất 3 giây mới về. Đo thêm thời gian đến lúc danh sách đúng xuất hiện. Một phiên Chrome tự động chỉ giúp tìm dấu hiệu.

## 4. CPU và bộ nhớ

Performance → Record → lọc, chuyển trang → Stop. Xem Main và Bottom-up. Nếu phần lớn thời gian nằm trong Layout, kiểm tra JS có liên tục đọc kích thước rồi sửa DOM. Nếu JavaScript chiếm nhiều thời gian, tìm hàm tốn CPU trước khi đề nghị nâng cấu hình backend.

Memory → Heap snapshot. Chụp trước và sau nhiều vòng quay về cùng màn hình, thu gom rác rồi so sánh Detached nodes và Retainers. Ví dụ listener gắn trên window có thể giữ một danh sách đã rời DOM. Lab mạng chậm sau sửa ghi nhận 130 listener qua ba vòng sau thu gom, JS heap khoảng 2660 → 2711 → 2718 KiB. Ba vòng quá ngắn để kết luận có hay không có leak.

## 5. Thí nghiệm

[bench.py](bench.py) tạo PostgreSQL tạm qua Unix socket, seed 10.000 task, 2.500 đã xong, build Go ở cổng 18058 và dọn sau khi chạy. [perf.mjs](perf.mjs) điều khiển Chrome Windows bằng Playwright và thu số liệu qua DevTools Protocol cùng web-vitals. Chỉ chạy khi cổng lab trống. Trang demo 8080 dùng DB riêng.

Trên WSL có Go, PostgreSQL, Python, npm và Chrome Windows ở Program Files, chạy trong thư mục bài. WINDOWS_NODE có thể trỏ đến node.exe bằng đường dẫn /mnt/c/... hoặc dùng bản đã đặt trong ~/.cache/task58/node_modules/node-win-x64/bin/node.exe.

```bash
npm ci --ignore-scripts
BASELINE=1 python3 bench.py
python3 bench.py
```

Baseline đảo [bản vá](optimization.patch) trong bản sao tạm. Mỗi cấu hình chạy ba vòng sau lần mở đầu. Một vòng gồm Cần làm → Tất cả → trang sau → trang trước → tìm Router 1 → xóa từ khóa. Thời gian gồm thao tác tự động, kiểm tra DOM và hai lần debounce 300 ms. Mạng giả lập dùng độ trễ 150 ms, tải xuống 5 Mbps, tải lên 1 Mbps.

| Lần đo đầu tiên đủ hai cấu hình | Trước | Sau |
|---|---:|---:|
| GET danh sách + summary mỗi vòng | 6 + 6 | 6 + 0 |
| Trung vị local | 797 ms | 770 ms |
| Trung vị mạng chậm | 1784 ms | 1760 ms |
| TTFB trung bình danh sách mạng chậm | 150 ms | 150 ms |
| CLS mạng chậm | 0,490 | 0,087 |
| LCP mạng chậm | 556 ms | 556 ms |
| INP mạng chậm | 8 ms | 8 ms |

Đo lại qua BASELINE=1 và bản mới cho trung vị mạng chậm 1791 → 1766 ms, CLS 0,940 → 0,087. Chênh lệch 24 ms nhỏ so với dao động giữa các lượt. Local INP từng tăng từ 144 lên 248 ms, chạy lại bản cũ cũng gặp 256 ms. Cần thêm mẫu trước khi kết luận. Hai thay đổi JS và CSS được đo cùng nhau nên chưa tách riêng tác động từng thay đổi.

### Đọc thay đổi

- [app.js](../../../backend/cmd/api/ui/app.js) giữ summary đã kiểm tra trong RAM từng tab. load luôn đọc danh sách, chỉ dùng lại số đếm khi chưa hết hạn. Mốc 30 giây là lựa chọn cho demo. Hết hạn thì lần đọc kế tiếp mới làm mới. Tab đứng yên có thể cũ lâu hơn.
- save bỏ cache trước khi ghi. Khi thành công, BroadcastChannel báo các tab cùng origin. Tải lại hoặc quay về tab cũng đọc mới. Nếu đang ghi thì hoãn làm mới. Kênh này không đồng bộ sang máy khác. Khi có đăng nhập cần xóa cache lúc đổi tài khoản.
- [style.css](../../../backend/cmd/api/ui/style.css) dành sẵn chiều cao cho tiến độ và thông báo thường. Trước đó khi dòng Đang tải biến mất, danh sách bị kéo lên. Thông báo lỗi dài vẫn có thể làm đổi bố cục.
- Chrome đã kiểm tra cập nhật từ tab khác, số đã xong 2500 → 2499, ép summary trả 503, tải lại và ghi đưa số đếm về 2500. Nếu thay đổi yêu cầu số liệu tức thời, có thể bỏ cache và đo lại tải. Để hoàn tác cả hai thay đổi từ gốc repo, kiểm tra bằng `git apply --check -R exercises/phase-05/lesson-08/optimization.patch`, sau đó dùng cùng lệnh bỏ --check, build lại Go và khởi động lại vì UI được nhúng trong binary.

## 6. Hỏi đáp và tiêu chí duyệt

**Debounce đã đủ chưa?** Debounce gom thao tác gõ gần nhau. Cache tránh truy vấn lại số liệu chung sau khi người dùng ngừng gõ.

**Có tiết kiệm 50% chi phí không?** Chưa biết. Đã bớt sáu lần gọi summary mỗi vòng. Cần đo CPU, thời gian SQL, lưu lượng, tỷ lệ lỗi và chi phí thực tế dưới tải tương đương.

**Khi AI đề xuất tối ưu, cần yêu cầu gì?** Nêu thao tác bị chậm, số liệu gốc, giả thuyết, điều kiện đo lại, kết quả đúng sau ghi và sau lỗi, mức dữ liệu cũ chấp nhận được, cách hoàn tác. Tách mục tiêu giảm tải khỏi mục tiêu giảm thời gian chờ.
