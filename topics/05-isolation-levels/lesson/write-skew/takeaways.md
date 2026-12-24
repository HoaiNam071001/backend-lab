### Cần nhớ

- Lost update: hai người ghi **cùng một dòng**. Write skew: đọc chung, ghi **khác dòng**.
- `REPEATABLE READ` chặn được cái đầu, không chặn được cái sau.
- Viết được luật thành **ràng buộc của database** (`UNIQUE`, `CHECK`, `EXCLUDE`) thì chắc chắn nhất, không phụ thuộc isolation level.

### Còn phantom thì sao?

**Phantom** là chạy lại cùng một câu `SELECT` trong một transaction mà thấy thêm dòng mới. Ở `READ COMMITTED` thì có. Ở `REPEATABLE READ` của Postgres thì không, vì cả transaction dùng một ảnh chụp. (Chuẩn SQL cho phép phantom ở mức này, Postgres làm chặt hơn.)

### Chọn mức nào cho dự án?

Phần lớn dự án để mặc định `READ COMMITTED`, và dùng `FOR UPDATE` hoặc ràng buộc ở những chỗ cần. Nơi có luật phức tạp trên nhiều dòng thì `SERIALIZABLE` đỡ phải nghĩ hơn, miễn là có thử lại.

### Câu hỏi phỏng vấn hay gặp

- Write skew khác lost update thế nào?
- Vì sao snapshot isolation không chặn được write skew?
