# Bài 2 · Vì sao API chậm khi CPU còn rảnh?

1. Tìm chỗ chờ trong luồng request (3 phút).
2. So sánh timeout và từ chối sớm (4 phút).
3. Chọn số liệu cần lấy trước khi nâng máy (3 phút).

Đi theo 1 → 2 → 3. Chi tiết Go và GC để tra cứu.

## 1. Mô hình

Giống 40 yêu cầu đọc trạng thái router qua bốn kênh IPC, 40 GET cùng đến một HTTP server trên loopback. Tối đa bốn tác vụ vào được dịch vụ giả lập cùng lúc. Các tác vụ khác chờ hoặc bị từ chối. Mỗi tác vụ giữ một chỗ 5 ms hoặc 100 ms. Với 100 ms, mười lượt mất khoảng một giây. Thêm CPU không tự tăng số chỗ hay giảm thời gian dịch vụ bên ngoài phản hồi.

## 2. Thực nghiệm

Trong thư mục bài, chạy go vet ./... để kiểm tra tĩnh rồi go run . để chạy năm đợt độc lập. Không cần database. Client có timeout 5 giây. Kết quả một lần chạy trên WSL2, thời gian có thể thay đổi.

| Chính sách | HTTP | p95 tất cả | p95 thành công | Goroutine trước / sau 30 ms / sau đóng |
|---|---|---:|---:|---|
| 5 ms, chờ | 40 × 200 | 56 ms | 56 ms | 1 / 108 / 1 |
| 100 ms, chờ | 40 × 200 | 1009 ms | 1009 ms | 1 / 202 / 1 |
| 100 ms, hạn 250 ms | 8 × 200, 32 × 504 | 253 ms | 203 ms | 1 / 202 / 1 |
| 100 ms, từ chối khi đầy | 4 × 200, 36 × 503 | 101 ms | 101 ms | 1 / 28 / 1 |

p95 của 40 mẫu là mẫu thứ 38 sau khi xếp thời gian tăng dần. Tách riêng p95 thành công để tránh lỗi trả nhanh làm đẹp số liệu. Bộ đếm goroutine gồm cả client và server trong cùng tiến trình. Mốc 30 ms không phải đỉnh. Không đo CPU hay RAM trong bài này.

## 3. Quyết định vận hành

Trước khi duyệt thêm tài nguyên, đo thời gian chờ lấy chỗ, thời gian chiếm chỗ, số chỗ đang dùng, lỗi, CPU và RAM ở cả ứng dụng lẫn dịch vụ sau nó. Đối chiếu với mục tiêu tỷ lệ thành công và độ trễ. Tăng pool có thể đẩy quá tải sang database. Không áp dụng các ngưỡng minh họa vào production.

**Tự kiểm tra**. Nếu mục tiêu là ít nhất 95% request trả 200 trong 300 ms, có nên duyệt giới hạn 250 ms chỉ vì p95 đẹp hơn? Đề xuất một phép đo hoặc một thay đổi để thử tiếp.

## Tra cứu [main.go](main.go)

- backend dùng channel có sức chứa 4 làm mô hình pool. defer trả chỗ khi xử lý xong. Giới hạn đồng thời khác rate limit, vốn giới hạn số lượt theo thời gian.
- context.WithTimeout đặt hạn chung cho chờ chỗ và làm việc. Cả hai nhánh theo dõi ctx.Done(). Nếu phía sau bỏ qua hủy thì client có thể đã hết chờ mà công việc vẫn chạy. Mã 504 mô phỏng gateway hết hạn chờ dịch vụ và 503 báo bận.
- measure dùng httptest.NewServer, mở đợt GET và đếm trạng thái. p95 dùng phương pháp nearest rank. Mã 0 dành cho lỗi client không nhận được phản hồi.
- Goroutine chờ có thể giữ dữ liệu trong RAM. GC chỉ thu hồi đối tượng không còn được tham chiếu tới. Muốn điều tra leak, lặp tải và kiểm tra heap còn sống cùng số goroutine sau mỗi đợt khi server vẫn chạy. Trở về 1 sau đóng server chưa chứng minh không có leak.

## Quyết định D · Rút ngắn thời gian giữ chỗ

Mục tiêu là ít nhất 38/40 request vừa trả HTTP 200 vừa hoàn tất trong 300 ms. Bộ đếm ok_300ms kiểm tra cả hai điều kiện trên từng request trước khi sắp xếp thời gian. Chạy lại go vet và go run với pool 4, cùng 40 GET mỗi đợt. Kịch bản slow (100 ms) đạt 8/40, p95 1009 ms. Kịch bản faster (20 ms) đạt 40/40, p95 207 ms. Cả hai trả 40 mã 200.

Mỗi đợt cần khoảng 10 lượt dùng pool. Giảm thời gian giữ chỗ giúp cả những request chờ phía sau. Thí nghiệm chỉ thay timer, chưa tối ưu SQL thật. Trước khi duyệt cần đo riêng thời gian đợi pool và thời gian chạy truy vấn, kiểm tra kết quả dữ liệu, tải DB và lặp lại cùng workload.
