### Retry đúng gồm bốn phần

1. **Chỉ retry lỗi tạm thời**: timeout, `503`, `429`, mất kết nối. Đừng retry `400`, `401`, `404`, gọi lại bao nhiêu lần cũng thế.
2. **Chỉ retry thao tác idempotent**, hoặc có idempotency key (chủ đề 19).
3. **Backoff + jitter**, có trần cho mỗi lần chờ. Server gửi `Retry-After` thì theo nó.
4. **Giới hạn** số lần và tổng thời gian (chủ đề 16).

### Jitter không chỉ cho retry

- Cron của 1.000 máy cùng chạy lúc 0 giờ: thêm lệch ngẫu nhiên.
- Cache hết hạn cùng lúc: thêm ngẫu nhiên vào TTL (chủ đề 31).

### Câu hỏi phỏng vấn hay gặp

- Vì sao exponential backoff thôi là chưa đủ?
- Dịch vụ đã sửa xong mà vẫn không lên được, có thể vì sao?
- Lỗi nào nên retry, lỗi nào không?
