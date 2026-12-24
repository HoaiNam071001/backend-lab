### Cần nhớ

- Consumer nào cũng phải chịu được trùng. Không có ngoại lệ.
- Để **ràng buộc duy nhất** của database quyết định, đừng dùng `if`.
- Khóa chống trùng là mã của **sự kiện** (do bên gửi đặt), không phải vị trí trong Kafka. Bên gửi gửi lại thì vị trí khác nhưng mã vẫn vậy.

### Nhiều việc vốn đã chịu được trùng

`SET trạng_thái = 'đã giao'` làm hai lần vẫn thế. `balance = balance + 10` thì không. Viết được kiểu thứ nhất thì khỏi cần inbox.

### Việc ở ngoài database thì sao?

Gửi email, gọi API ngân hàng: không nằm chung transaction được. Khi đó gửi kèm một **idempotency key** để bên kia tự bỏ trùng (chủ đề 19).

### Câu hỏi phỏng vấn hay gặp

- Consumer nhận trùng message thì xử lý thế nào?
- Vì sao `INSERT` vào inbox phải cùng transaction với công việc?
