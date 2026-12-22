Bấm **Chạy tất cả** để chạy 5 cách với cùng tham số rồi so sánh.

- Cột **Đúng?**: chỉ bản naive sai.
- Cột **Thời gian**: chỉ đo một lần nên dao động. Đặt "Mở rộng cửa sổ race" = 0 để so tốc độ công bằng hơn, vì `Gosched` làm mọi bản chậm theo cách khác nhau.
- Thử tăng **Số goroutine** lên 1.000: CAS và channel chậm đi rõ rệt, atomic thì gần như không.

Số đo chuẩn hơn (benchmark chạy nhiều lần, 1.000 goroutine, máy M1 Pro): **atomic 68 ns** mỗi lần cộng, **mutex 122 ns**, **CAS 330 ns**, **channel 563 ns**.
