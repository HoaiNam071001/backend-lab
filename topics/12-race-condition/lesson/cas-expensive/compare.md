Chạy với nhiều bộ tham số để thấy ranh giới:

| Tham số | Kết quả đo trên M1 Pro |
|---|---|
| Mặc định: 8 goroutine, 20 µs | CAS đốt CPU gấp ~5 lần mutex, thời gian ngang nhau |
| 2 goroutine | CAS vẫn tính thừa ~33%, ít tranh chấp hơn nên đỡ hơn |
| 1 goroutine | Không ai chen, CAS không thừa lần nào |
| Thời gian tính = 0 µs, 2.000 lần cập nhật | Bất ngờ: CAS vẫn **chậm hơn** mutex khoảng 3 lần, vì 8 nhân liên tục tranh nhau một ô nhớ |

CAS chỉ thật sự thắng khi **ít tranh chấp và phép tính rẻ**.
