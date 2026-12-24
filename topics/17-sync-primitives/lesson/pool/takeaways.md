### Khi nào dùng sync.Pool

Cần đủ cả ba:

1. Vật **lớn** hoặc được tạo **rất nhiều** (hàng chục nghìn lần mỗi giây).
2. Thời gian dùng ngắn, xong là bỏ.
3. Profile cho thấy cấp phát là vấn đề thật.

**Đừng dùng cho connection DB:** đồ trong Pool biến mất lặng lẽ mà không ai gọi `Close`. Dùng `pgxpool` (chủ đề 01).

### Cần nhớ

- Lấy ra là `Reset`.
- `Put` rồi thì không đụng tới nữa.
- Đưa **con trỏ** vào pool, đưa thẳng slice vào thì chính việc `Put` lại cấp phát.

### Câu hỏi phỏng vấn hay gặp

- `sync.Pool` khác một connection pool ở đâu?
- Vì sao đồ trong `sync.Pool` có thể tự biến mất?
