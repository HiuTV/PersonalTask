# Tiến độ

**Giai đoạn 1 đã tổng kết. Tiếp theo là Giai đoạn 2, Bài 1 về luồng xử lý và chẩn đoán lỗi.** Còn đối chiếu DevTools Network trên laptop. Đã thống nhất ADR 001–004.

- Môi trường chính là Ubuntu trên WSL2, Go 1.26.8. Node.js ở thư mục gốc là bản tham khảo lịch sử. Từng kiểm tra bằng curl trên cổng 3000, bản Node chỉ xét path nên POST health trả 200.
- Bài 1 đã build Go và kiểm tra listener 127.0.0.1:8080. curl và log khớp 3 GET thành công, 404 và 405 kèm Allow GET. Có thực nghiệm riêng về keep-alive, chunked, timeout và UTF-8.
- Bài 2 đã thử định tuyến theo Host, quan sát DNS cache và truy vấn A, AAAA, CNAME, NS. WSL từng trả 192.168.1.1 cho example.com, chưa rõ nguyên nhân.
- Bài 3 đã kiểm tra SAN bằng chứng chỉ tạm. Khi đo, tên miền gốc hiutinmin.space có NS Cloudflare nhưng WSL không nhận A hoặc AAAA. Đã xác minh TLS 1.3 với example.org. Chưa đổi DNS hay triển khai.
- Bài 4 đã đo curl HTTPS example.org, HTTP 200 sau khoảng 117 ms. Cần củng cố cách xác định nơi trả 404 và tách thời gian chờ sau TLS.
- Giai đoạn 2 rút gọn còn ba bài. AI thực hiện và kiểm chứng. Người học tập trung vào vận hành, tối ưu và quyết định kỹ thuật. Xem [lộ trình](ROADMAP.md).
