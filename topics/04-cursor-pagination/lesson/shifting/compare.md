Mỗi bản sai theo một kiểu:

- `OFFSET`: **lặp** khi có bài mới.
- Cursor thiếu `id`: **sót** khi có bài trùng thời gian.
- Cursor đủ cặp: không lặp, không sót.

Đặt **Số bài mỗi trang** = 7: số bài sót giảm từ 14 còn 5. Dữ liệu mẫu có 7 bài trùng thời gian mỗi nhóm, nên hầu hết ranh giới trang tình cờ khớp ranh giới nhóm. Lỗi nhiều hay ít tùy dữ liệu, vì vậy rất dễ lọt qua test.
