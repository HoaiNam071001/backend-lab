### Trước khi shard, thử hết những thứ này

Shard làm mất join, transaction và khóa ngoại giữa các shard. Làm sau cùng:

1. Index, sửa query (chủ đề 02, 03).
2. Cache, read replica.
3. Dời dữ liệu cũ đi (chủ đề 11).
4. Tách bảng lớn sang database riêng.
5. Mua máy to hơn. Thường rẻ hơn mấy tháng lương.
6. Shard.

### Chọn shard key

- Có trong **hầu hết** query. Query thiếu nó phải hỏi mọi shard.
- Nhiều giá trị khác nhau, và không giá trị nào chiếm quá lớn.
- Không tăng dần theo thời gian.
- Không bao giờ đổi trên một dòng.

### Sự cố thật

- [Discord](https://discord.com/blog/how-discord-stores-trillions-of-messages): chia tin nhắn theo kênh và khoảng thời gian, một server lớn có sự kiện là cả cụm chậm.
- [Figma](https://www.figma.com/blog/how-figmas-databases-team-lived-to-tell-the-scale/): cho code chạy **như đã shard** trên một database trước, chắc chắn mọi query đều có shard key rồi mới tách thật.

### Câu hỏi phỏng vấn hay gặp

- Chọn shard key cho bảng tin nhắn của ứng dụng chat?
- Một khách hàng chiếm một nửa tải thì làm gì?
- Vì sao hỏi nhiều shard làm p99 xấu đi, dù từng shard vẫn nhanh?
