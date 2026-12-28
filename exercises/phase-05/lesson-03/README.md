# Bài 5.3 · JavaScript chờ API và cập nhật UI

1. A–D · Main thread, event loop, Promise, async/await (12 phút).
2. E–F · Giảm số lần gọi và tránh ghi đè kết quả mới (11 phút).
3. G · Đo độ trễ khi luồng chính bận (7 phút).

Nên chạy lần lượt bốn nút, dự đoán trước khi xem kết quả. Tùy chọn xem Network và Performance trong Chrome DevTools.

## Chạy lại

Từ thư mục gốc chạy lệnh dưới, mở [trang local](http://127.0.0.1:8053) trên laptop rồi chọn Chạy cả 4 thử nghiệm. Ctrl+C dừng server. Mở trực tiếp file HTML không chạy được bài HTTP.

```bash
python3 exercises/phase-05/lesson-03/server.py
```

[server.py](server.py) chỉ nghe loopback, dùng thread riêng cho từng request để truy vấn thứ hai có thể vượt truy vấn đầu. Mọi request dùng cùng origin với [trang HTML](index.html). Server trả JSON có độ trễ giả lập, không truy cập Task Service hoặc PostgreSQL. [app.js](app.js) chứa logic và [results.txt](results.txt) ghi một lượt Chrome headless Windows qua HTTP tới WSL. Thời gian có thể thay đổi theo tải.

## A–D · Đọc order() và wait()

Trong một trang, JavaScript thao tác DOM thường chạy trên main thread. Browser có thể xử lý mạng song song. Call stack chứa các hàm đang chạy. Khi một đoạn đồng bộ đang chạy, callback cho click và timer trên cùng luồng phải chờ. Event loop điều phối các lượt công việc. Sau mỗi task, trình duyệt xử lý microtask đến khi hàng đợi đó rỗng và có cơ hội cập nhật hình ảnh khi đến kỳ.

Promise đại diện cho kết quả sẽ hoàn thành hoặc thất bại. Hàm async trả Promise. Khi gặp await, hàm tạm ngưng và đăng ký phần tiếp tục, cho phép bên gọi chạy tiếp. Đoạn tính toán dài trong async vẫn chiếm luồng. wait(0) trong lab là hàm tự viết dùng setTimeout, không phải vòng lặp chờ.

Chrome ghi Bắt đầu → Cuối đoạn đồng bộ → Promise → Timer. Hàm then của Promise đã hoàn thành vào hàng microtask. Timer 0 ms phải chờ lượt task sau. Trong lab, callback timer giải quyết Promise rồi then mới thêm chữ Timer. Thay wait(0) bằng await Promise.resolve() trong vòng lặp có thể tiếp tục làm chậm giao diện vì chuỗi microtask vẫn phải chạy hết.

## E · Đọc typing()

Mô phỏng sáu lần nhập cách nhau khoảng 100 ms. Đây là đếm callback, không gửi HTTP.

| Cách | Kết quả | Ứng dụng |
|---|---|---|
| Gọi trực tiếp | 6 lần | Lọc danh sách nhỏ trong RAM |
| Debounce 300 ms | 1 lần, Router | Chờ ngừng gõ để tìm |
| Throttle 300 ms ở đầu khoảng | 2 lần, R và Rout | Giới hạn tần suất xử lý khi cuộn |

Throttle trong lab bỏ qua lần cuối nếu chưa hết khoảng chờ. Chọn thêm lượt cuối khi cần xử lý giá trị cuối cùng. Khoảng 300 ms là lựa chọn minh họa.

## F · Đọc scenario()

Gửi Router ở mốc 0, Router WAN sau khoảng 100 ms. Server trì hoãn 2 giây và 200 ms tương ứng. Thời gian tính từ đầu từng kịch bản.

| Cách | Quan sát | Kết quả trên UI |
|---|---|---|
| Ghi mọi kết quả | Router WAN 308 ms, Router 2.006 ms | Router, sai |
| Kiểm tra số thứ tự | Router WAN 306 ms, Router 2.005 ms | Router WAN |
| AbortController và số thứ tự | Hủy Router, Router WAN 316 ms | Router WAN |

Mỗi search giữ một id. Chỉ id mới nhất có quyền đổi kết quả. AbortController báo cho fetch dừng yêu cầu cũ. Phải kiểm tra response.ok vì HTTP 500 vẫn có thể trả về Response. Bỏ qua AbortError do hủy có chủ đích. Khi kết hợp debounce trong sản phẩm, tăng phiên bản ngay lúc input đổi, kể cả khi xóa ô, trước khi chờ timer. Chặn cả lỗi và cập nhật loading từ yêu cầu cũ. Số thứ tự này chỉ nằm trên trình duyệt.

**Hủy fetch có hoàn tác dữ liệu không?** Không. Backend có thể đã xử lý hoặc commit. Tránh suy từ việc client ngừng chờ sang trạng thái ghi trong database.

## G · Đọc measure()

40 đoạn tính toán giả lập, mỗi đoạn giữ luồng khoảng 5 ms. Bản chạy liền kết thúc công việc sau 200 ms, timer được xử lý sau 201 ms. Bản chia nhỏ bằng timer cho callback đầu tiên chạy sau 5 ms, công việc kết thúc sau 364 ms. Chi phí lên lịch và thời gian chờ timer làm tổng tăng. Đây là chỉ báo độ trễ phục vụ callback, chưa đo FPS hay độ trễ click thực tế. Vòng lặp bận chỉ dùng để gây nghẽn trong lab. Nếu tính toán nặng kéo dài, thử Web Worker cho phần tính toán, cập nhật DOM ở main thread và đo lại.

## Hỏi đáp

**Vì sao cả hai API thành công mà UI sai?** Thứ tự trả về phụ thuộc thời gian xử lý. Cần so giá trị người dùng đang tìm với phản hồi được dùng để render. Debounce giảm lượt gửi nhưng vẫn có thể có hai request đang chạy.

### Thảo luận cuối bài

1. **Hàm async vẫn làm treo UI 3 giây.** Người học đề nghị tìm đoạn giữ main thread. Ghi lại thao tác trong DevTools → Performance, chọn tác vụ dài ở Main và xem Bottom-up. Nếu tốn thời gian tính toán, thử chia nhỏ hoặc Web Worker. Nếu tốn thời gian dựng DOM, giảm số dòng hiển thị. Đo lại với cùng dữ liệu.
2. **Dashboard có một API lỗi.** Chọn C, Promise.allSettled giữ kết quả riêng của từng yêu cầu. Nếu chỉ render sau khi await cả nhóm, API chậm nhất vẫn giữ giao diện chờ. Cho mỗi phần tự hiển thị khi có dữ liệu, xử lý lỗi và timeout riêng. Khi dùng fetch, kiểm tra response.ok vì HTTP 503 vẫn có thể cho Promise fulfilled.
3. **Hủy sau commit.** Task vẫn tồn tại. Khi retry cùng ý định tạo task, dùng lại Idempotency-Key. Backend cần lưu key và kết quả cùng giao dịch với task, có ràng buộc duy nhất theo chủ sở hữu, thao tác và key. Đây là thiết kế dự kiến.
