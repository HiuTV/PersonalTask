# Tiến độ

**Đã tổng kết Giai đoạn 3.** Đã tổng kết giai đoạn 1 và 2. Còn đối chiếu DevTools trên laptop. Đã thống nhất ADR 001–005.

- Môi trường chính là Ubuntu trên WSL2, Go 1.26.8. Node.js ở thư mục gốc là bản tham khảo lịch sử. Từng kiểm tra bằng curl trên cổng 3000, bản Node chỉ xét path nên POST health trả 200.
- Bài 1 đã build Go và kiểm tra listener 127.0.0.1:8080. curl và log khớp 3 GET thành công, 404 và 405 kèm Allow GET. Có thực nghiệm riêng về keep-alive, chunked, timeout và UTF-8.
- Bài 2 đã thử định tuyến theo Host, quan sát DNS cache và truy vấn A, AAAA, CNAME, NS. WSL từng trả 192.168.1.1 cho example.com, chưa rõ nguyên nhân.
- Bài 3 đã kiểm tra SAN bằng chứng chỉ tạm. Khi đo, tên miền gốc hiutinmin.space có NS Cloudflare nhưng WSL không nhận A hoặc AAAA. Đã xác minh TLS 1.3 với example.org. Chưa đổi DNS hay triển khai.
- Bài 4 đã đo curl HTTPS example.org, HTTP 200 sau khoảng 117 ms. Cần củng cố cách xác định nơi trả 404 và tách thời gian chờ sau TLS.
- Giai đoạn 2 rút gọn còn ba bài. AI thực hiện và kiểm chứng. Người học tập trung vào vận hành, tối ưu và quyết định kỹ thuật. Xem [lộ trình](ROADMAP.md).
- Bài 2.1 đã chạy go vet, build và curl cho 4 trường hợp (200, 404 sai route, 404 thiếu task, 400 sai ID). Người học chọn B, kiểm tra hợp đồng API và URL trước khi sửa.
- Bài 2.2 đã chạy go vet và go run với 40 GET mỗi đợt. Khi tác vụ mất 100 ms, số thành công là 40 khi chờ, 8 khi giới hạn 250 ms, 4 khi từ chối ngay nếu đầy. Đã chọn D. Mô phỏng giảm 100 xuống 20 ms nâng số HTTP 200 trong 300 ms từ 8 lên 40 trên 40.
- Bài 2.3 đã chạy vet, test, benchmark, pprof và ba lượt đo tra cứu. Người học ưu tiên điều tra SQL, kiểm tra success rate và dữ liệu trước khi duyệt. Đã giải thích giới hạn pool. Đã đồng ý chuyển sang Giai đoạn 3.
- Đã xác minh checkpoint Giai đoạn 2 e34aacd trên GitHub. Đã chọn 1B 2B 3B 4B 5A 6C 7B 8A 9B 10C. Hợp đồng đề xuất trong exercises/phase-03/lesson-01. Đã chốt B2 và tự mở lại cha. Đích là microservices theo ADR 004.
- Bài 3.3 đã triển khai CRUD RAM trong backend. Vet, build, test và curl qua. Đã cài gcc và libc6-dev trên WSL, CGO_ENABLED=1. go test -race và 20 lần chạy riêng TestConcurrentDeleteCreate (1.000 lượt) không báo data race. Chưa có xác thực. Đã chọn C theo ADR 005, thông báo bất đồng bộ chưa triển khai.
- Bài 3.4 đã bổ sung validation, mã lỗi JSON, request ID, log và recovery. Vet, build, 5 hàm test và curl qua. Đã chọn C và tái hiện 201, 415, 415 khi đổi Content-Type.
- Bài 3.5 đã thêm lọc, tìm kiếm, sắp xếp và phân trang. Vet, build và test với race detector qua. Benchmark 100.000 task trong RAM, trang 1 và 4.000 khoảng 43 ms mỗi lần. Đã chọn C, đo điểm nghẽn trước khi tăng CPU. Tiếp theo là Bài 4.1 về lưu trữ bền vững.
