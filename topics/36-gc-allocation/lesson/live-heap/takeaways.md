### Chi phí GC phụ thuộc hai thứ

> chi phí = (công mỗi lần chạy) × (số lần chạy)

- **Công mỗi lần**: theo số object và con trỏ còn sống. Bài này.
- **Số lần chạy**: theo tốc độ cấp phát. Hai bài trước.

### Hai núm chỉnh

- `GOGC=100` (mặc định): heap to gấp đôi thì chạy GC. Đặt 200 thì chạy thưa hơn, tốn RAM hơn.
- `GOMEMLIMIT=900MiB`: trần mềm, gần chạm thì GC chăm hơn. **Nên đặt trong container**, khoảng 90% giới hạn RAM, để đỡ bị hệ điều hành giết vì hết RAM.

Xem GC của chương trình bất kỳ: chạy với `GODEBUG=gctrace=1`.

### Thứ tự nên làm

1. Giảm cấp phát ở chỗ nóng.
2. Đặt `GOMEMLIMIT`.
3. Thử `GOGC`.
4. Cache rất lớn: bỏ con trỏ, hoặc đưa ra Redis.

### Câu hỏi phỏng vấn hay gặp

- GC của Go đi tìm cái gì? Vì sao cache lớn nằm yên vẫn tốn CPU?
- `GOGC` và `GOMEMLIMIT` khác nhau thế nào?
