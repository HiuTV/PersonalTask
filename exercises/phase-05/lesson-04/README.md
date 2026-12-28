# Bài 5.4 · Khi HTTP 200 làm giao diện hiện undefined

A–B đọc kiểu TypeScript (7 phút). C–D phân biệt lỗi build, dữ liệu và hợp đồng (9 phút). E–F sinh kiểu và kiểm tra API (9 phút). Tùy chọn đọc [kiểu sinh tự động](contract.d.ts).

## A–B · Từ Go sang TypeScript

Frontend dùng id để hiển thị và tạo URL cập nhật task. JavaScript trả undefined khi đọc thuộc tính thiếu. TypeScript kiểm tra code dựa trên kiểu đã khai báo trước khi chạy. Kiểu bị xóa khi phát JavaScript.

| Khái niệm | Ví dụ và lý do |
|---|---|
| interface | interface TaskSummary { id: number; title: string } mô tả hình dạng dữ liệu |
| type | type Status = "todo" \| "in_progress" \| "done" giới hạn giá trị được dùng trong code |
| enum | Schema OpenAPI liệt kê các trạng thái bằng enum. Công cụ sinh kiểu tạo union chuỗi ở trên. Không cần thêm enum TypeScript riêng. |
| Generic | Promise<Task> mô tả giá trị trả về khi thao tác bất đồng bộ thành công |

due_at bắt buộc có mặt và có thể null. due_at? cho phép bỏ hẳn trường, khác với giá trị null. Thời gian truyền qua JSON là chuỗi. Cần kiểm tra định dạng và chuyển đổi khi dùng.

## C–D · Tin kiểu ở đâu?

[client.ts](client.ts) lấy kiểu Task của phản hồi 200 theo đường dẫn GET trong [openapi.json](openapi.json). decodeTask nhận unknown, dùng Ajv kiểm tra cấu trúc và ajv-formats để kiểm tra date-time. Chỉ chuyển dữ liệu hợp lệ cho label. Với fetch thật, kiểm tra HTTP status trước khi chọn schema. Khi lỗi, hiển thị trạng thái không tải được và ghi request ID thay vì tạo đường dẫn /api/tasks/undefined.

Nếu viết ép kiểu bằng as Task, compiler tin khai báo của lập trình viên mà không kiểm tra JSON. Schema cũng không chứng minh đúng nghiệp vụ, ví dụ task có thuộc người đang đăng nhập không. Cần kiểm thử quyền ở backend.

## E · Một nguồn mô tả hợp đồng

OpenAPI mô tả path, method, tham số, response và schema. Swagger UI có thể hiển thị mô tả thành tài liệu tương tác. Lab này chỉ dùng openapi-typescript sinh kiểu và Ajv xác thực phản hồi, chưa cài Swagger UI. File OpenAPI là mẫu viết tay cho GET /api/tasks/{id} trả 200, chưa bao phủ CRUD hay lỗi. Không sửa contract.d.ts bằng tay.

Khi frontend gọi BFF và BFF gọi Go, mỗi ranh giới có hợp đồng riêng. BFF có thể đổi tên trường cho UI một cách có chủ đích. Nên kiểm tra cả hai chiều, tránh bắt UI phụ thuộc trực tiếp vào cấu trúc nội bộ của Go.

## F · Chạy lại

Dùng Node 24, npm, Python 3 và Go của dự án. Trong thư mục bài học chạy các lệnh sau.

```bash
npm ci --ignore-scripts
npm run check
npm test
```

Trên WSL tại lúc thử, node và npm chưa nằm trong PATH của shell. Đã dùng Node 24.22.3 do VS Code Server cung cấp và npm 10.9.4 trong cache người dùng. Nếu cần dùng lại hai bản này trong phiên shell hiện tại, chạy dòng sau trước các lệnh trên.

```bash
export PATH="$(dirname "$(find ~/.vscode-server/bin -name node -type f | head -1)"):$HOME/.cache/task54/bin:$PATH"
```

[verify.py](verify.py) sao chép module Go cần thiết vào thư mục tạm, kiểm tra kiểu sinh có khớp bản lưu, rồi chạy [probe.go](probe.go). Probe mở HTTP server loopback tạm bằng handler thật, dùng memory.Store, POST một task và GET lại. Chỉ bản sao được đổi JSON tag từ id thành task_id. [check.mjs](check.mjs) kiểm tra cả phản hồi đúng và sai. Các file tạm được dọn sau khi chạy.

| Trường hợp đã đo | Kết quả |
|---|---|
| Go gốc, kiểu gốc | 201 rồi 200, hiển thị #1 · Check WAN |
| Go đổi tên, kiểu cũ | Build vẫn qua, bỏ kiểm tra runtime sẽ hiện #undefined · Check WAN |
| Go đổi tên, schema cũ | Ajv từ chối vì thiếu id |
| Sửa OpenAPI trong bản sao và sinh lại kiểu | TypeScript báo TS2339 tại task.id |
| id dạng chuỗi, status closed hoặc ngày sai | Cả ba bị từ chối |
| Thêm trường lạ, giữ các trường hợp lệ | Qua theo chính sách cho phép mở rộng phản hồi |

npm test thành công khi phát hiện đúng các lỗi cố ý. Khi cập nhật hợp đồng thật, chạy npm run generate, review diff, build consumer và kiểm tra response của provider. Nếu phải đổi tên trường, có thể giữ tạm cả hai tên với cùng giá trị, chuyển dần client, theo dõi phiên bản cũ và chỉ gỡ sau thời hạn tương thích. Chưa bật kiểm tra trên GitHub Actions.

## Hỏi đáp

**Tại sao cần cả kiểm tra build và runtime?** Build bắt cách sử dụng sai khi kiểu đã đổi. Kiểm tra runtime bắt phản hồi lệch hợp đồng kể cả lúc file kiểu chưa đổi. Test tích hợp dùng chính phản hồi HTTP để phát hiện lệch sớm trong CI.

### Đáp án cuối bài

1. Build TypeScript chỉ kiểm tra code với kiểu đã khai báo. JSON từ mạng vẫn cần được kiểm tra tại ranh giới nhận dữ liệu.
2. Thêm cancelled có thể làm UI thiếu nhãn, màu, bộ lọc, quy tắc chuyển trạng thái hoặc tính sai tỷ lệ hoàn thành. Client dùng enum đóng có thể từ chối cả phản hồi. Thử client cũ với dữ liệu mới trước khi phát hành.
3. Chọn C. Hỗ trợ tạm cả owner_id và user_id, kiểm tra giá trị khớp, chuyển từng consumer và xác nhận không còn phụ thuộc cũ trước khi gỡ. Nếu client từ chối trường lạ, cần cập nhật client trước hoặc tách phiên bản.
