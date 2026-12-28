# Bài 4.6 · Connection Pool

A–B hiểu connection và pool (6 phút). C–D đọc số liệu (9 phút). E–F lập ngân sách kết nối (10 phút). G chẩn đoán (5 phút). Tùy chọn đọc [mã Go](main.go).

## A–B · Khi 100 yêu cầu đến cùng lúc

Một kết nối trực tiếp là một phiên trao đổi với PostgreSQL qua Unix socket hoặc TCP. Tương tự việc tái sử dụng kết nối quản trị router, dùng lại phiên đã mở giúp tránh lặp lại thiết lập và xác thực. PostgreSQL dành tài nguyên cho từng phiên.

Mỗi instance Go tạo pool khi khởi động. Acquire mượn kết nối. Khi hết chỗ, yêu cầu chờ đến khi có người trả hoặc hết hạn. Release trả kết nối cho pool. Close đóng pool khi dừng ứng dụng. Giữ cùng kết nối từ BEGIN tới COMMIT hoặc ROLLBACK. Giải phóng rows, transaction và kết nối cả khi gặp lỗi.

## C · Chạy lại trong thư mục bài học

```bash
go vet ./...
go run .
```

Module Go riêng dùng pgxpool, PostgreSQL personal_task_lab qua Unix socket WSL. Mỗi cấu hình mở sẵn đủ kết nối, tối đa 40, rồi thả 100 goroutine cùng lúc. Chỉ truy vấn đọc. Không đo HTTP, kết nối mới hay mạng cloud. Xem [lượt 1](results.txt), [lượt 2](results-2.txt), [lượt 3](results-3.txt).

- sleep giữ kết nối khoảng 20 ms bằng pg_sleep, cho phép chờ mượn 5 giây.
- bounded chạy cùng SQL, chỉ cho chờ mượn 75 ms. Truy vấn đã lấy được kết nối có thể hoàn thành sau mốc này.
- sum tính tổng từ 1 đến 100.000 trong PostgreSQL, kiểm tra kết quả 5.000.050.000. Không mô phỏng đầy đủ truy vấn task.

| Pool | sleep p95 tổng (ms), lượt 1 | bounded thành công trên 100, lượt 1 |
|---:|---:|---:|
| 2 | 1003,07 | 8 |
| 5 | 389,89 | 20 |
| 10 | 206,99 | 40 |
| 20 | 103,55 | 80 |
| 40 | 62,19 | 100 |

wait đo từ lúc bắt đầu mượn tới khi có kết nối. sql đo từ lúc mượn được tới khi đọc xong kết quả. total gồm cả hai cho từng yêu cầu. p95 chỉ tính các yêu cầu thành công, cần xem kèm timeout. Không cộng hai p95 riêng để suy ra p95 tổng. batch_ms là thời gian hoàn thành cả đợt.

## D · Tăng pool có giúp không?

Trung vị của ba giá trị p95, mỗi lượt 100 phép tính sum thành công.

| Pool | p95 chờ (ms) | p95 SQL (ms) | p95 tổng (ms) |
|---:|---:|---:|---:|
| 10 | 132,04 | 17,96 | 147,78 |
| 20 | 122,67 | 37,84 | 144,71 |
| 40 | 102,20 | 85,81 | 146,42 |

Khi tăng song song, thời gian chờ mượn giảm và thời gian thực hiện SQL tăng. Tổng gần như đi ngang. Có thể có tranh chấp tài nguyên, chưa đo CPU hay I/O để kết luận nguyên nhân. Nếu mục tiêu giả định là p95 dưới 160 ms cho sum, pool 10 là mức nhỏ nhất đã thử đạt ở cả ba lượt. Chạy lại tải thật, theo dõi lỗi và trả về cấu hình cũ nếu không đạt.

## E · Dự toán trước khi scale

Đo local max_connections 100, superuser_reserved_connections 3, reserved_connections 0. Tối đa 97 chỗ cho kết nối thường nếu chưa có phiên khác. Ví dụ tự dành thêm 17 cho công cụ và dự phòng, còn 80 cho ứng dụng. Tổng dự toán trực tiếp bằng tổng số instance dự kiến nhân số kết nối tối đa mỗi pool theo từng dịch vụ. Ví dụ 10 × 5 + 5 × 3 + 5 × 3 = 80. Đây là bài toán giả định. Phải tính cả worker, lượt triển khai chồng lấn và các ứng dụng khác. Xem [Cloud Run autoscaling](https://docs.cloud.google.com/run/docs/about-instance-autoscaling).

## F · Pool trung gian

PostgreSQL local dùng pgxpool trực tiếp. Khi dùng Supabase, Supavisor là pooler chia sẻ, PgBouncer là lựa chọn pooler riêng của Supabase. Session mode gắn kết nối database với phiên client. Transaction mode cho phép dùng lại kết nối phía database sau giao dịch. Theo dõi cả giới hạn client và số kết nối phía database. Shared transaction mode của Supavisor không hỗ trợ prepared statements, cần cấu hình driver tương thích và kiểm thử trước khi chuyển. Xem [hướng dẫn Supabase](https://supabase.com/docs/guides/database/connecting-to-postgres).

## G · Hỏi đáp vận hành

**API chậm trong khi SQL nhanh?** Đo thời gian Acquire, số timeout, pgxpool.Stat().AcquiredConns(), MaxConns() và mức tăng CanceledAcquireCount(). Nếu pool đầy, kiểm tra kết nối bị giữ lâu, rows chưa đóng và transaction chưa kết thúc. Tại PostgreSQL xem state, wait_event_type, wait_event, xact_start và pg_blocking_pids(pid) trong pg_stat_activity. Request còn chờ pool ở Go chưa gửi SQL đến PostgreSQL.

**Có tăng pool ngay?** Đối chiếu ngân sách toàn hệ thống, p95 và tỷ lệ thành công trước. Với lỗi tạm thời do cạn pool có thể trả 503 theo hợp đồng API. Tránh retry dồn dập. Chưa thay đổi backend hay cloud.

### Thảo luận cuối bài

1. Chia đều 80 chỗ cho 20 instance kết nối trực tiếp, mỗi instance có một pool tối đa 4 kết nối. Cần tính lại khi thêm worker hoặc thay đổi số instance.
2. Người học chọn kiểm tra thêm. Với 20/20 kết nối đã được mượn, Acquire p95 3 giây và SQL p95 10 ms, đo thời gian từ Acquire thành công tới Release. Đối chiếu với lưu lượng, transaction mở lâu, khóa và các nhánh lỗi quên trả kết nối. Chỉ thử tăng trong ngân sách nếu tải thực sự cần thêm, rồi so p95 và tỷ lệ thành công cùng tải.
3. Chọn B. Phân bổ ngân sách cho từng service và kiểm tra rò rỉ để hạn chế việc Task Service chiếm hết kết nối của User Service.
