# Bài 3 · Khi nào nên duyệt một tối ưu?

1. Tìm hàm tốn CPU bằng pprof (3 phút).
2. So sánh tốc độ, CPU và bộ nhớ (4 phút).
3. Cân nhắc nâng máy hay thêm instance (2 phút).
4. Đặt tiêu chí duyệt và hoàn tác (3 phút).

## Bài toán và cách đọc code

Giống tra một bảng lease DHCP theo ID, scan duyệt lần lượt O(n). indexed dựng một map từ ID đến vị trí trong slice, tốn O(n) để dựng và trung bình O(1) mỗi lần tra. [main.go](main.go) giả định ID duy nhất và dữ liệu chỉ đọc. Nếu cho sửa, cần đồng bộ map với slice khi thêm, xóa hay đổi thứ tự. ID trùng có thể khiến hai cách trả kết quả khác nhau.

## Lặp lại trên WSL2

Chạy trong thư mục bài. go vet kiểm tra tĩnh, go test kiểm tra dữ liệu đúng, sai ID và danh sách trống. go run đo tải cố định. Benchmark đo thời gian trung bình mỗi lần tìm. Profile riêng scan tránh trộn hai bài đo có số vòng lặp khác nhau.

```bash
go vet ./...
go test ./...
for i in 1 2 3; do go run .; done
go test -run '^$' -bench=Lookup -benchmem
d=$(mktemp -d)
go test -run '^$' -bench=Lookup/scan -cpuprofile "$d/cpu.out" -o "$d/lookup.test"
go tool pprof -top "$d/lookup.test" "$d/cpu.out"
```

## Kết quả trên WSL2

Vet và test thành công. Mỗi phương án chạy tuần tự 100.000 lần tìm với cùng chuỗi ID, 10% cố ý không tồn tại. Trung vị từng chỉ số qua ba lượt với 10.000 task, không tính dựng chỉ mục vào thời gian đọc.

| Chỉ số | Duyệt | Chỉ mục |
|---|---:|---:|
| Lượt tra/giây | 600.341 | 41.989.055 |
| CPU tiến trình cho 100.000 lần tra | 167,507 ms | 2,397 ms |
| p95 của lô 1.000 lần tra | 2,000 ms | 0,0328 ms |
| Kết quả sai | 0 | 0 |

Thời gian dựng chỉ mục trung vị 0,256 ms. HeapAlloc tăng khoảng 287 KiB khi dựng map. Đây là ước lượng sau GC, không phải RSS. Số đo nhỏ có nhiễu, có thể âm. Với 10 task, p95 lô lần lượt 11,27 và 11,73 µs, chưa thấy lợi ích rõ rệt.

Benchmark riêng với 10.000 task đo 1680 và 19,62 ns/op. Cả hai 0 B/op sau khi dựng dữ liệu. Profile chỉ chạy scan ghi nhận 99,1% mẫu CPU tại scan.func1 trong phạm vi bài đo, không suy ra tỷ lệ CPU của API. flat là thời gian lấy mẫu ngay trong hàm, cum tính cả hàm con.

## Quyết định vận hành

Một lần tra tiết kiệm khoảng 1,66 µs. Nếu API mất 100 ms và chỉ tra một lần, ưu tiên đo thời gian chờ DB và mạng. Nếu hàm chạy hàng nghìn lần mỗi request, đo profile toàn ứng dụng. Nâng máy khi thiếu tài nguyên trên instance, thêm instance khi tải chia được và tầng sau còn sức chứa. Dữ liệu RAM riêng từng instance có thể lệch nhau.

Trước khi duyệt, chốt mục tiêu p95 HTTP, tỷ lệ lỗi và ngân sách RAM. Thử cùng tải đọc/ghi, xác nhận dữ liệu đúng và so với bản gốc. Giữ đường quay lại scan nếu lỗi tăng hoặc vượt ngân sách. Chưa đo HTTP, tải đồng thời hoặc ghi trong bài này.

**Tự kiểm tra**. API mất 100 ms, chỉ tra ID một lần. AI đề xuất duyệt map vì tốc độ tra cứu tăng 70 lần. Bạn muốn xem số đo nào trước khi quyết định?

## Hỏi đáp cuối Giai đoạn 2

**Tình huống giả định**. CPU backend 25%, CPU database 95%, đã dùng 95/100 kết nối. Ưu tiên tìm truy vấn chậm và xem kế hoạch thực thi. Hai số p95 của API và SQL không nhất thiết đến từ cùng request.

**Tăng từ 2 lên 10 instance có thể làm chậm hơn không?** Có. Mỗi pool tối đa 50 kết nối thì tổng trần tăng từ 100 lên 500, dù thực tế có thể mở ít hơn. Database còn tối đa 5 chỗ trước khi tính phần dự phòng. Các kết nối mới có thể bị từ chối ngay cả khi CPU còn rảnh. Quan sát số kết nối đang dùng, thời gian đợi pool và lỗi mở kết nối. Đặt ngân sách pool theo số instance tối đa và chừa chỗ cho tác vụ khác.

**SQL p95 giảm từ 2.800 xuống 200 ms, có deploy ngay?** Người học chọn kiểm tra tỷ lệ thành công và tính đúng đắn. Dùng cùng dữ liệu, tài khoản và tải để so kết quả, quyền sở hữu, p95/p99 API, lỗi, CPU database và độ trễ ghi. Nếu đạt mục tiêu, triển khai giới hạn và theo dõi ngưỡng hoàn tác đã thống nhất.
