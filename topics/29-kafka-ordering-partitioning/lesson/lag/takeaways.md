### Cần nhớ

- Song song tối đa = **số partition**.
- Trước khi thêm máy: gộp lô, bỏ bớt lời gọi mạng trong consumer.
- Chọn số partition theo lúc cao điểm của **năm sau**, vì thêm thì dễ mà bớt thì không được.

### Đọc lag cho đúng

Lag 10.000 là nhiều hay ít? Tùy tốc độ xử lý. Đổi sang **thời gian**: message cũ nhất đã chờ bao lâu. "Trễ 10 phút" thì ai cũng hiểu.

Xem nhanh:

```bash
kafka-consumer-groups.sh --bootstrap-server localhost:9092 --describe --group ten-nhom
```

### Rebalance

Consumer vào hoặc ra thì Kafka chia lại partition, và cả nhóm có thể khựng lại. Xử lý một lô quá `max.poll.interval.ms` (mặc định 5 phút) thì Kafka tưởng consumer chết, chia lại, rồi người khác làm lại từ đầu. Lag tăng, lô càng to, càng dễ quá giờ: một vòng xoáy.

### Câu hỏi phỏng vấn hay gặp

- Thêm consumer mà lag không giảm. Vì sao?
- Rebalance là gì, khi nào xảy ra?
