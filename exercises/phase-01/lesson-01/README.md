# Bài 1 · Từ socket TCP đến HTTP handler

[Mở main.go](main.go) · [Lộ trình](../../../ROADMAP.md)

Mục tiêu là nhìn một request trong Network và chỉ ra đoạn Go nào tạo từng phần của response. Trợ lý viết và chạy code. Người học dự đoán, đối chiếu và giải thích. Tài liệu được bổ sung khi có câu hỏi mới.

## Chọn phần học

Đã học luồng TCP → Go handler → HTTP response. Đã kiểm tra 5 trường hợp bằng curl và log. Lộ trình ngắn nhất là 1 → 2. Thời lượng dưới đây là ước tính.

| Chọn | Nội dung | Thời gian |
|---|---|---|
| 1 | DevTools Network trên laptop. Đối chiếu GET / và GET /api/health với curl và log theo mục 3 | 5–10 phút |
| 2 | Tự giải thích hành trình một lần bấm link và phân biệt 404 với 405. Có thể làm trên điện thoại | 3–5 phút |
| 3 | Tùy chọn. Ôn cách đếm byte, rune và ký tự khi kiểm tra tiêu đề task | 5 phút |

DNS và TLS thuộc phần sau của Giai đoạn 1. Validation phía server có thể học khi làm CRUD.

## 0. Nếu bắt đầu từ trang trắng, ta sẽ nghĩ thế nào?

Hãy đọc theo thứ tự dưới đây trước khi xem toàn bộ code. Mỗi dòng giải quyết một vấn đề vừa xuất hiện.

| Điều muốn làm | Vướng mắc | Quyết định và lý do |
|---|---|---|
| Báo backend đã khởi động | In chữ chỉ đưa dữ liệu ra terminal. Trình duyệt biết gửi tới đâu? | Chọn địa chỉ và port. Dùng loopback để học local. 8080 là lựa chọn của bài, có thể thay bằng cổng trống khác. |
| Nhận kết nối | Khai báo chuỗi địa chỉ chưa khiến kernel mở socket | Gọi ListenAndServe để mở TCP listener và xử lý HTTP. Chọn thư viện chuẩn để tập trung vào hành vi ứng dụng. |
| Biết có khởi động thành công không | Port có thể đã bị chiếm | Xử lý lỗi trả về. Chọn dừng tiến trình vì bài này chỉ có một server. |
| Trả lời trình duyệt | Thư viện hiểu HTTP nhưng chưa biết nội dung trang quản lý task | Truyền handler. Nó nhận thông tin từ r và ghi câu trả lời qua w. |
| Vừa có trang hiển thị vừa có dữ liệu trạng thái | Cùng một port cần trả hai loại nội dung | Dùng path phân biệt tài nguyên. Link trên trang tạo request tiếp theo khi bấm. |
| Cho client hiểu dữ liệu | Một chuỗi byte có thể là HTML, JSON hoặc văn bản | Đặt Content-Type trước khi ghi. Dùng JSON encoder để xử lý cả dấu nháy và ký tự đặc biệt. |
| Không trả thành công cho URL gõ sai | Handler chung nhận mọi đường dẫn | Trả 404 và return để không ghi thêm nội dung. |
| Chỉ cho phép đọc trạng thái | Chỉ xét path thì POST cũng thành công | Kiểm tra method và trả 405 kèm Allow cho tài nguyên có thật. |
| Kiểm chứng đường đi | Nhìn giao diện không thấy toàn bộ request và response | Log method và path ở server rồi so với curl hoặc Network ở client. |

Hai switch giúp tách kiểm tra request khỏi chọn nội dung khi học. Đây là lựa chọn minh họa. Đổi lại, thêm đường dẫn phải sửa cả hai nơi. Hàm writeJSON xuất hiện vì hai API dùng chung cách trả JSON.

## 1. Tiến trình sống bao lâu?

Trong C, bạn có thể viết vòng lặp gọi accept sau socket, bind và listen. Trong Go, net/http thực hiện công việc tương ứng bên trong ListenAndServe. Trên một router, đây là phần giúp web daemon chờ trình duyệt truy cập ngay cả khi đang không có ai mở trang quản trị.

- go.mod đặt tên module example.com/lesson01 và yêu cầu Go tối thiểu 1.26.8. Tên này không tạo bản ghi DNS. Module chứa các package. Dấu chấm trong go run . chỉ package ở thư mục hiện tại.
- package main khai báo package thực thi. Sau khởi tạo, Go gọi func main(). Khi main trả về, tiến trình kết thúc. Chỉ gọi fmt.Println sẽ in ra terminal rồi kết thúc nếu hết lệnh.
- import đưa các package vào phạm vi sử dụng của file. log ghi log, net/http xử lý HTTP, fmt định dạng đầu ra và encoding/json chuyển dữ liệu Go thành JSON.
- const address là hằng chuỗi. 127.0.0.1 là loopback IPv4. Server chỉ bind vào địa chỉ này trong môi trường Linux. Dòng Starting server được in trước khi bind nên chưa chứng minh cổng đã mở.
- Trong log.Fatal(http.ListenAndServe(...)), Go phải tính đối số trước. ListenAndServe chờ và phục vụ kết nối. Nếu cổng bận, nó trả lỗi, log.Fatal in lỗi rồi thoát với mã 1. Trong lúc chạy bình thường, log.Fatal vẫn chưa được gọi.

## 2. Theo dấu một lần bấm liên kết

Trình duyệt tải GET / và nhận HTML. Thẻ a chứa đường dẫn /api/health. Khi bấm, trình duyệt điều hướng đến URL đó và hiển thị JSON thay cho trang trước. Đây là hai request, có thể dùng chung kết nối TCP. Trình duyệt có thể tự yêu cầu thêm favicon.

Ví dụ rút gọn của request HTTP/1.1 thứ hai, kết thúc bằng dòng trống.

```http
GET /api/health HTTP/1.1
Host: 127.0.0.1:8080

```

TCP chuyển dòng byte có thứ tự. HTTP quy định cách đọc các byte thành dòng yêu cầu, header và body nếu có. net/http phân tích chúng rồi gọi handleRequest cho từng request.

- http.HandlerFunc chuyển hàm thành kiểu có phương thức ServeHTTP mà thư viện yêu cầu. Có thể hình dung như đăng ký callback trong C.
- r có kiểu *http.Request, tức con trỏ tới struct. Go cho phép dùng dấu chấm để truy cập trường qua con trỏ. Với /api/health?probe=1, r.URL.Path vẫn là /api/health.
- w là http.ResponseWriter, một interface mô tả các phương thức ghi phản hồi. fmt.Fprint(w, ...) ghi cho client. log.Printf ghi ra log của tiến trình. Hai %s lần lượt nhận method và path.
- switch đầu tiên kiểm tra đường dẫn. Path lạ trả 404. Path đã biết nhưng method khác GET trả 405 kèm header Allow. return kết thúc lần xử lý này. Go không tự chạy tiếp sang case kế như C.
- switch thứ hai chọn nội dung. HTML mô tả giao diện. JSON biểu diễn dữ liệu. map[string]string là bảng tra có khóa và giá trị đều là chuỗi. Các trường ở /api/info là dữ liệu mẫu local.
- writeJSON đặt Content-Type trước khi ghi body. Encoder ghi JSON trực tiếp vào w. Trong if err := ...; err != nil, Go khai báo biến lỗi rồi kiểm tra nó. nil nghĩa là không có lỗi ở đây. Nếu đã gửi header thì không thể đổi status cho phản hồi đó nữa.

Phản hồi thực tế đã bỏ header Date khi trích dẫn.

```http
HTTP/1.1 200 OK
Content-Type: application/json
Content-Length: 47

{"message":"Backend is running","status":"OK"}
```

Dòng đầu cho biết kết quả. Content-Type mô tả cách đọc body. Content-Length tính theo byte, gồm cả ký tự xuống dòng do Encoder ghi. Dòng trống phân cách header với body. Lần ghi body đầu tiên ngầm gửi 200 nếu chưa đặt status. Thứ tự khóa JSON không ảnh hưởng ý nghĩa.

## 3. Thực nghiệm và kết quả

Đã build bằng go build, chạy binary rồi dùng ss và curl. Có thể xem lại bằng go run . trong thư mục bài học. Lệnh này biên dịch và chạy ở foreground. Dùng Ctrl+C để dừng. Trong terminal thứ hai, ss -ltn 'sport = :8080' lọc TCP listener. curl -i hiện cả header và body, -X POST chọn phương thức POST.

```bash
curl -i http://127.0.0.1:8080/
curl -i http://127.0.0.1:8080/api/health
curl -i http://127.0.0.1:8080/api/info
curl -i http://127.0.0.1:8080/missing
curl -i -X POST http://127.0.0.1:8080/api/health
```

| Log sau khi bỏ thời gian | Status | Nội dung quan sát |
|---|---|---|
| GET / | 200 | HTML có liên kết |
| GET /api/health | 200 | JSON như trên |
| GET /api/info | 200 | Task Manager, 0.1.0, local |
| GET /missing | 404 | 404 page not found |
| POST /api/health | 405 | Method Not Allowed, header Allow: GET |

Đã thấy LISTEN trên 127.0.0.1:8080 và đã dừng server sau kiểm tra. DevTools chưa đối chiếu. Khi server chạy, mở Network, bật Preserve log, tải trang gốc rồi bấm Check backend health. So sánh Method, URL, Status và Response Headers với curl, sau đó so tab Response với body.

## 4. Hỏi đáp ôn tập

**Vì sao chỉ in Starting server chưa đủ?** In log không tạo socket. Hãy xem địa chỉ LISTEN trong ss và gửi một request để biết server có trả lời HTTP hay không.

**Nếu bỏ kiểm tra method thì sao?** Với switch chỉ xét path, POST /api/health cũng vào nhánh ghi JSON và nhận 200. Đây là dự đoán từ code. Bản Go đã chạy có kiểm tra method.

**404 có nghĩa là mất kết nối không?** Nhận được 404 tức là đã có phản hồi HTTP. Nếu không có tiến trình lắng nghe, kết nối TCP có thể bị từ chối trước khi gửi được HTTP request.

**Health OK chứng minh điều gì?** Handler có thể trả JSON. Bài này chưa kiểm tra database hay dịch vụ khác.

## 5. Câu hỏi của người học

**Từ đâu biết cần thêm thành phần nào khi mới bắt đầu?** Hãy đặt một mục tiêu quan sát được, thử hình dung chương trình hiện tại sẽ làm gì, rồi tìm phần còn thiếu. Ví dụ nếu chỉ cần trang HTML thì chưa cần JSON encoder. Khi có thêm API trả dữ liệu, encoder mới có ích. Xem bảng ở mục 0.

## 6. Hỏi đáp về xử lý đồng thời

**Chỉ listen đã đủ hiển thị trang chưa?** Kernel có thể hoàn tất TCP handshake khi hàng đợi còn chỗ. Ứng dụng vẫn phải nhận kết nối, đọc request và gửi HTTP response. Go có thể trả HTML trực tiếp. Không cần API JSON riêng. Router nghe trên port 80 không tự nhận kết nối đến port 8080. Listener 127.0.0.1:8080 cũng không khớp với đích LAN 192.168.1.1:8080.

**Nếu client A xử lý lâu thì B phải chờ không?** Nếu vòng lặp gọi accept rồi xử lý xong A mới quay lại accept thì B phải chờ ứng dụng. Với fork, tiến trình cha có thể tiếp tục accept và thu hồi tiến trình con đã thoát bằng waitpid với WNOHANG. Với HTTP/1.1, net/http dùng goroutine phục vụ từng kết nối, có thể xử lý nhiều request nối tiếp trên cùng kết nối. Go runtime lập lịch nhiều goroutine trên các OS thread.

**Một lõi CPU có thể làm mất lần tăng không?** Có. Concurrency cho phép hai công việc tiến triển xen kẽ. Parallelism là thực thi cùng lúc. Ví dụ minh họa khi tách đọc và ghi, A đọc 0, B đọc 0, A ghi 1, B ghi 1. Đây là một lịch có thể xảy ra, không phải kết quả đo hay cam kết về cách biên dịch ++. Go không bảo đảm ++ là nguyên tử.

**Dùng lock ở đâu?** Với bộ đếm chung, dùng cùng một sync.Mutex để bảo vệ toàn bộ thao tác đọc, sửa và ghi. Mọi nơi đọc bộ đếm trong lúc có thể có người ghi cũng phải dùng khóa đó. Hai truy cập cùng vùng nhớ thiếu đồng bộ, có ít nhất một lần ghi và ít nhất một truy cập không nguyên tử, có thể tạo data race. Chỉ khóa từng lần đọc và ghi riêng lẻ có thể tránh data race nhưng vẫn mất lần tăng. Đây là lỗi logic do thứ tự thực hiện (race condition). main.go hiện tạo dữ liệu riêng cho từng request nên chưa cần khóa cho dữ liệu đó.

## 7. Routing và ý nghĩa của GET, POST

**Có cần handler riêng cho từng bộ lọc?** GET /api/tasks và GET /api/tasks?status=completed cùng đọc danh sách nên có thể dùng chung handler. Cả hai có r.URL.Path bằng /api/tasks. Handler có thể đọc r.URL.Query().Get("status") để lọc. Go không tự lọc. POST /api/tasks cũng có cùng path nhưng method khác, nên có thể chuyển đến hàm tạo task.

**Vì sao chọn POST dù tiêu đề chỉ có một ký tự?** GET yêu cầu đọc và được coi là an toàn theo nghĩa client không yêu cầu thay đổi trạng thái. Trình duyệt có thể tải trước liên kết. Dùng GET để tạo task có thể khiến task xuất hiện ngoài ý muốn. API dự kiến dùng POST để gửi dữ liệu cho server xử lý và tạo task. JSON trong body là lựa chọn định dạng. POST cũng có thể có query và gửi lại POST có thể tạo bản ghi trùng.

**Đã kiểm chứng bằng curl**. GET /api/health có và không có ?status=completed đều trả 200, cùng JSON và log GET /api/health vì code chỉ log method và path. POST JSON tới /api/health trả 405 với Allow: GET. GET /api/tasks trả 404 vì chưa triển khai.

## 8. Retry và ranh giới HTTP response

**TCP đã chống lặp, sao retry POST vẫn có thể tạo hai task?** TCP xử lý byte trùng trong cùng luồng. HTTP retry là request mới. Kiểm tra title không phân biệt được hai lần tạo có chủ ý. Một cách thiết kế là dùng lại Idempotency-Key khi retry cùng thao tác và cấp key mới cho thao tác mới. Backend cần xử lý đồng thời nhất quán, ví dụ bằng ràng buộc duy nhất theo tài khoản, thao tác và key kết hợp transaction. Chưa triển khai trong bài này.

**Khi socket còn mở, làm sao biết đã nhận đủ?** TCP không giữ ranh giới giữa các lần ghi. Với hai GET dưới đây, HTTP/1.1 dùng dòng trống để kết thúc header rồi đếm số byte body theo Content-Length. Nếu dùng Transfer-Encoding: chunked thì đọc từng khối đến khối 0 và kết thúc phần trailer. Một số phản hồi khác dùng việc đóng kết nối làm mốc. HEAD và 204 không có body.

Trong WSL, chạy go run . trong thư mục bài và dùng terminal khác cho lệnh sau. Hai URL trong cùng lệnh cho phép curl tái sử dụng kết nối.

```bash
curl --noproxy '*' -sS --http1.1 -i -w 'bytes=%{size_download} new_connections=%{num_connects} local_port=%{local_port}\n' http://127.0.0.1:8080/api/{health,info}
```

Ngày 26/12/2026, cả hai trả 200, cổng client 44300. health nhận 47 byte với 1 kết nối mới, info nhận 64 byte với 0 kết nối mới. Các số đo sau body do curl in thêm. Cổng client có thể thay đổi.

**Go tạo response ra sao?** w.Header().Set đặt Content-Type trước lần ghi đầu. json.NewEncoder(w) chọn đích ghi, Encode(data) ghi JSON kèm LF. Khi chưa có status, lần Write đầu ngầm chọn 200. Với hai body nhỏ này, net/http tự tính Content-Length. Khi mở trực tiếp, trình duyệt thường phân tích text/html như HTML, dù nội dung trông giống JSON. Content-Type mô tả định dạng, không chuyển đổi dữ liệu.

## 9. Streaming khi chưa biết kích thước body

**Xuất CSV từ router khi chưa đọc hết bảng kết nối thì báo độ dài thế nào?** Trong HTTP/1.1 có thể dùng Transfer-Encoding: chunked. Mỗi khối gồm độ dài payload tính theo byte viết ở hệ 16, CRLF, payload rồi CRLF. Ví dụ 1,Go kèm LF dài 5 byte. Khối cuối có độ dài 0, sau đó là các trailer nếu có và dòng trống. Không gửi kèm Content-Length. HTTP/2 dùng frame và cờ END_STREAM.

**Tại sao cần Flush?** Streaming là tạo và gửi dần. Buffering là giữ tạm dữ liệu, thường để gom nhiều lần ghi nhỏ. Sau khi ghi một lô, Flush yêu cầu Go đẩy dữ liệu đang đệm. Proxy vẫn có thể đệm tiếp. Không có quan hệ 1-1 bắt buộc giữa lần Write, HTTP chunk và TCP segment. Sau khi đã gửi 200, lỗi đọc dữ liệu giữa chừng không thể sửa thành status 500.

**Thực nghiệm tạm trên loopback, không thay main.go.** Go ghi ba dòng CSV, Flush rồi đợi 250 ms sau mỗi dòng. curl --http1.1 --raw -i cho thấy ba khối 9, 5, 7 byte và khối 0. Lần đầu khoảng 0,9 ms đến byte phản hồi đầu tiên, 755 ms đến khi hoàn tất. Lần thứ hai mở 0 kết nối mới. Với Content-Length 1000, server gửi 500 byte và chờ 2 giây. curl --max-time 1 báo lỗi 28 sau 1001 ms. Đây là giới hạn do client đặt. Nếu đóng kết nối sớm, body vẫn thiếu.

## 10. Chọn giao thức cho Live System Log

**Router ít RAM và CPU có nên dùng WebSocket?** Có thể. Với log văn bản một chiều, thử SSE trước vì trình duyệt có EventSource tự kết nối lại và Go có thể dùng handler HTTP sẵn có. Cả hai đều giữ kết nối và cần giới hạn hàng đợi cho client chậm. Muốn biết phương án nào nhẹ hơn, đo CPU và RAM với cùng số client, tốc độ log và kích thước bản tin.

**Khi im lặng 10 phút thì sao?** Polling mỗi giây tạo khoảng 600 lượt hỏi đáp mỗi tab dù TCP được tái sử dụng. Long polling giữ request đến khi có dữ liệu hoặc hết hạn rồi client hỏi lại. SSE giữ một response cho nhiều sự kiện. WebSocket cho phép hai phía gửi độc lập. Hai phương án cuối vẫn có thể gửi heartbeat.

**Khi cần gửi lệnh?** Gửi thường xuyên và nhận kết quả tương tác thì WebSocket phù hợp. Nếu thỉnh thoảng mới đổi mức log, có thể dùng SSE để nhận log và PATCH riêng để cập nhật cấu hình.

**Chunk có phải một dòng log?** Không. SSE dùng Content-Type text/event-stream. Với sự kiện đơn giản, server ghi data: WAN up\n\n rồi Flush. Dòng trống kết thúc sự kiện. Flush đẩy dữ liệu đang đệm nhưng không thay thế dòng trống. Đây là ví dụ thiết kế, chưa chạy SSE.

## 11. Client đọc log chậm

**Vì sao TCP Flow Control chưa đủ?** Khi phía nhận đọc chậm, cửa sổ nhận TCP có thể thu hẹp. Khi bộ đệm gửi đầy, Write có thể phải chờ. Nếu nguồn sinh log vẫn đẩy vào hàng đợi ứng dụng, hàng đợi này vẫn có thể tăng. TCP không biết bản ghi nào được phép bỏ.

**Bỏ bản ghi nào?** Với màn hình Live Log ưu tiên hiện tại, dùng bộ đệm vòng giới hạn dung lượng. Khi đầy, ghi đè bản ghi cũ nhất chưa gửi. Ví dụ 100 log/s vào và 20 log/s ra khiến 400 chỗ trống đầy sau khoảng 5 giây. Đây là ước tính với tốc độ đều. Giới hạn thêm kích thước bản ghi để kiểm soát RAM. Dùng số thứ tự để báo khoảng bị bỏ qua. Bản lưu phục vụ kiểm toán cần chính sách lưu riêng. Không thể rút lại byte đã giao cho TCP.

## 12. Đếm byte và ký tự trong HTTP

Content-Type cho biết cách diễn giải body. Khi mở trực tiếp, text/plain hiển thị nguyên văn thẻ HTML, text/html cho trình duyệt phân tích thẻ. charset=utf-8 chỉ ra cách giải mã byte thành văn bản.

**Tại sao len("Xin chào") bằng 9?** Unicode gán mã U+00E0 cho à. UTF-8 biểu diễn mã đó bằng hai byte C3 A0. Trên Linux, một char của C chỉ chứa một byte. Chuỗi C "Xin chào" cần 10 byte kể cả NUL, còn strlen trả 9. Trong Go, string là dãy byte bất biến, không cần NUL. s[6] là byte C3, còn range giải mã rune và trả vị trí bắt đầu tính bằng byte.

**Thực nghiệm**. Server Go tạm bằng httptest.NewServer ghi text/plain; charset=utf-8 với fmt.Fprint, không thêm xuống dòng. Client đọc body và header thật.

| Chuỗi Go | len | utf8.RuneCountInString | Content-Length |
|---|---:|---:|---:|
| "Hello" | 5 | 5 | 5 |
| "Xin chào" | 9 | 8 | 9 |
| "Xin cha\u0300o" | 10 | 9 | 10 |

Dòng cuối dùng a và dấu huyền tách rời. Hai cách viết cùng hiển thị 8 cụm ký tự. Dùng byte cho kích thước body truyền đi, rune cho điểm mã Unicode và cụm ký tự (grapheme cluster) khi muốn đếm như người đọc. Không cắt chuỗi UTF-8 giữa các byte của một điểm mã.

## 13. Đáp án cuối bài

1. Nhận 404 qua HTTP/1.1 nghĩa là đã nhận phản hồi qua TCP. Proxy cũng có thể trả 404 trước khi request đến Go.
2. Socket chỉ bind vào 127.0.0.1:8080 không nhận kết nối gửi trực tiếp đến IP LAN của laptop.
3. Dùng một Idempotency-Key cho mỗi ý định tạo task, giữ nguyên khi retry. Xem mục 8 về transaction và chống trùng đồng thời.

Đã tổng kết theo yêu cầu. Để dành DevTools ở mục 3 cho buổi dùng laptop.
