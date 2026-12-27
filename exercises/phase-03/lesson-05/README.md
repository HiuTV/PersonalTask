# Bài 3.5 · Vì sao trả 20 task vẫn tốn thời gian?

1. Đọc truy vấn và kiểm tra kết quả (4 phút).
2. Hiểu thứ tự và phân trang (4 phút).
3. Đánh giá chi phí vận hành (5 phút).
4. Tùy chọn · So sánh cursor (2 phút).

## Từ màn hình đến Task Service

Giống màn hình log router, người dùng muốn xem các việc WAN quan trọng còn tồn đọng, mới nhất trước. Nếu UI chỉ tải 20 dòng rồi mới lọc, nó có thể báo trống dù dòng 21 khớp. Vì vậy Task Service lọc trước khi chia trang.

```http
GET /api/tasks?status=todo&priority=high&tag=wan&q=WAN&sort=-created_at&page=1&limit=20
```

- [query.go](../../../backend/internal/httpapi/query.go) chuyển chuỗi URL thành điều kiện. Mặc định trang 1, 20 dòng, mới nhất trước. Dự án chọn giới hạn 100 và trả 400 với mã `invalid_query` khi tham số lạ, lặp, rỗng hoặc sai giá trị. Nhờ vậy lỗi gõ nhầm không âm thầm làm mất bộ lọc.
- [list.go](../../../backend/internal/task/list.go) lấy bản sao các bản ghi dưới khóa đọc rồi nhả khóa để thao tác ghi có thể tiếp tục trong lúc sắp xếp. Các trường tham chiếu dùng chung phải được giữ bất biến.
- Mọi điều kiện phải cùng đúng. Mặc định bỏ task đã xóa, `trash=true` chỉ xem thùng rác. Tag khớp toàn bộ, q tìm chuỗi con trong tiêu đề. Cả hai bỏ qua hoa thường và giữ dấu.
- Đếm số khớp thành `total`, sắp xếp vị trí các dòng theo created_at, updated_at hoặc priority (low, medium, high). Dấu trừ đảo chiều. Khi bằng nhau, dùng ID cùng chiều để thứ tự ổn định nếu dữ liệu giữ nguyên.
- Bỏ qua `(page - 1) × limit` dòng rồi lấy tối đa limit dòng. Với 45 kết quả, trang 3 có 5 dòng, trang 4 có `tasks: []`. Cả hai trả total bằng 45.

## Kiểm chứng trong thư mục backend

```sh
go vet ./...
go build ./...
go test -race -count=1 ./...
go test -run '^$' -bench=BenchmarkList -benchmem -benchtime=5x -count=3 ./internal/task
```

[Test HTTP](../../../backend/internal/httpapi/query_test.go) kiểm tra ID theo thứ tự khi trùng thời gian, lọc kết hợp, thùng rác, trang vượt phạm vi và lỗi 400. Race detector không báo tranh chấp trong các test đã chạy.

[Benchmark](../../../backend/internal/task/list_test.go) tạo 100.000 task trước khi đo. Máy Ryzen 5 5600H, Linux amd64. Lấy trung vị của ba kết quả trung bình, mỗi lượt chạy 5 lần. Mỗi lần kiểm tra total và đủ 20 dòng.

| Truy vấn | Số khớp | ms/lần | MB cấp phát/lần |
|---|---:|---:|---:|
| Trang 1 | 100.000 | 43,0 | 20,9 |
| Trang 4.000 | 100.000 | 42,5 | 20,9 |
| tag=wan | 1.000 | 16,7 | 16,8 |
| q=router | 1.000 | 21,2 | 18,4 |

## Hỏi đáp vận hành

**Tại sao trang sâu gần bằng trang đầu?** Cả hai sao chép và duyệt n bản ghi, rồi sắp xếp k kết quả với chi phí O(k log k). Sau đó nhảy đến vị trí trong mảng rất rẻ. Chênh lệch nhỏ chưa chứng minh trang sâu nhanh hơn.

**Vì sao tìm kiếm cấp phát nhiều?** Tên mẫu có chữ hoa nên việc chuyển từng tiêu đề thành chữ thường tạo chuỗi mới. Đo được khoảng 100.018 lần cấp phát cho một lượt tìm kiếm. MB cấp phát là lượng tích lũy trong một lần gọi, khác với RAM đang giữ.

**Có cần tăng CPU ngay?** Phép đo chỉ bao gồm hàm List trong RAM. Cần đo thêm p95 HTTP dưới tải, tỉ lệ thành công, tính đúng, CPU và bộ nhớ. Khi chuyển sang PostgreSQL, kiểm tra kế hoạch truy vấn và chi phí đếm total riêng trước khi chọn index hay tăng tài nguyên.

**Khi nào cân nhắc cursor?** Trang đầu có ID 5, 4. Thêm 6 vào đầu thì trang thứ hai bỏ qua hai dòng 6, 5 và trả 4, 3. ID 4 bị lặp. Với cuộn liên tục theo thời gian tạo giảm dần, cursor lưu cặp (created_at, id) cuối trang để lấy các dòng đứng sau 4. Cách này khó nhảy thẳng tới trang 50 và vẫn có thể lệch nếu khóa sắp xếp thay đổi. Bản hiện tại dùng số trang. Đổi sang cursor riêng ở API vẫn chưa xử lý chi phí quét RAM.

**Duyệt tăng từ 1 lên 4 vCPU?** Người học chọn C, yêu cầu đo trước. Một lần gọi List sắp xếp tuần tự nên thêm lõi có thể giúp xử lý nhiều yêu cầu đồng thời mà ít cải thiện độ trễ của một yêu cầu riêng lẻ. Thử cùng dữ liệu ở hai mức tải (một yêu cầu và nhiều yêu cầu đồng thời). Đối chiếu p95, số yêu cầu thành công mỗi giây, tính đúng, CPU, RAM và chi phí. Chỉ duyệt khi mức cải thiện đáp ứng mục tiêu đã đặt. Cloud Run mới là tình huống giả định.
