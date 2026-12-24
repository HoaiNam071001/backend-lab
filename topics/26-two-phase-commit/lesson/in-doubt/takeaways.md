### Cần nhớ

- 2PC đổi **khả năng phục vụ** lấy **tính nguyên tử**: một bên chết là mọi bên đứng.
- Càng nhiều database tham gia, xác suất có một bên chết càng cao.
- Phần lớn ứng dụng chọn outbox (chủ đề 20) hoặc saga (chủ đề 25), chấp nhận trễ một chút.

### Chọn cách nào

| Tình huống | Dùng |
|---|---|
| Hai bảng có thể nằm chung một database | Transaction thường. Luôn thử cách này trước |
| Hai dịch vụ, trễ vài giây được | Outbox + consumer chống trùng |
| Nhiều bước, có thể phải hoàn lại | Saga |
| Tuyệt đối không được thấy trạng thái dở, các bên đều do mình quản lý, có người trực | 2PC |
| Bên kia là API của công ty khác | Không thể 2PC. Họ sẽ không giữ khóa giúp bạn |

### Câu hỏi phỏng vấn hay gặp

- Vì sao 2PC bị gọi là giao thức "chặn" (blocking)?
- Three-phase commit hay Paxos commit cải thiện điều gì?
- Vì sao microservice thường tránh 2PC?
