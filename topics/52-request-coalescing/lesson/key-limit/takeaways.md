### Chọn cách nào

| Tình huống | Dùng |
|---|---|
| Nhiều người hỏi **cùng một câu** | Gộp |
| Cùng câu, và chấp nhận cũ một chút | Gộp + cache ngắn |
| Rất nhiều server | Định tuyến theo key |
| Cùng chỗ nóng, **khác** câu | Giới hạn theo key |

Hệ thống thật dùng nhiều cách cùng lúc: gộp trước, phần không gộp được thì giới hạn.

### Khi viết thật

- Bộ giới hạn tạo theo key phải được **dọn** khi không dùng. Map chỉ thêm không xóa là rò rỉ bộ nhớ.
- Client nhận 503 phải chờ rồi mới thử lại, có jitter (chủ đề 20). Thử lại ngay thì công cốc.
- Nhiều server thì giới hạn thật là 3 × số server, trừ khi đã định tuyến theo key.

### Câu hỏi phỏng vấn hay gặp

- Khi nào singleflight không giúp được?
- Một khách hàng dùng quá nhiều làm chậm mọi khách khác. Cô lập thế nào?
