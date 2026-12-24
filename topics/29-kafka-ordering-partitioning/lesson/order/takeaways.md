### Cần nhớ

- Thứ tự chỉ có **trong một partition**. Muốn đúng thứ tự cho cái gì thì lấy cái đó làm **key**.
- Thường thì chỉ cần thứ tự cho **từng đơn hàng**, không cần cho cả hệ thống. Cần cả hệ thống nghĩa là một partition, hết song song.
- Key lệch (một khách chiếm 80%) thì một partition quá tải. Giống chọn shard key ở chủ đề 40.

### Thêm partition làm hỏng thứ tự

Kafka chọn partition bằng `hash(key) % số_partition`. Thêm partition thì key cũ chạy sang chỗ khác, trong khi message cũ của nó còn nằm ở chỗ cũ. Nên chọn dư ngay từ đầu.

### Phòng thân

Ghi kèm số phiên bản, và chỉ nhận trạng thái **mới hơn**: `UPDATE ... WHERE version < $1`. Khi đó sai thứ tự cũng không hại được.

### Câu hỏi phỏng vấn hay gặp

- Kafka đảm bảo thứ tự ở mức nào?
- Consumer xử lý song song mà vẫn giữ thứ tự thì làm sao?
