### Chọn cách nào

| Tình huống | Dùng |
|---|---|
| Mặc định | Retry ở **một** tầng, 2 đến 3 lần, có jitter |
| Dịch vụ quan trọng, nhiều client | Thêm retry budget 10% |
| Dịch vụ phía sau hay chết hẳn | Thêm circuit breaker (chủ đề 21) |

Budget và breaker khác nhau ở đâu? Budget chặn **retry**, request đầu tiên vẫn đi. Breaker chặn **cả request đầu tiên**.

### Cần nhớ

- Vẽ ra chuỗi gọi và hỏi: tầng nào đang retry? Tính tích của chúng.
- Theo dõi tỉ lệ `retry / tổng request`. Bình thường nó gần 0, tăng vọt là có chuyện.

### Câu hỏi phỏng vấn hay gặp

- Vì sao retry ở mọi tầng lại nguy hiểm?
- Retry budget hoạt động thế nào?
