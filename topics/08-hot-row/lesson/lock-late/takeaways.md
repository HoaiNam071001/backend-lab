### Quy tắc

> Trong một transaction: việc không ai tranh làm trước, dòng nóng để sau cùng, rồi commit ngay.

### Khi vẫn chưa đủ nhanh

1. Đưa dòng nóng ra khỏi transaction, nếu trễ một chút không sao: ghi sự kiện rồi cộng sau (chủ đề 23).
2. Chia ngăn hoặc gom lại, như bài trước.

### Câu hỏi phỏng vấn hay gặp

- Khóa dòng được nhả lúc nào: sau câu `UPDATE` hay sau `COMMIT`?
- Làm sao giảm tranh chấp mà không đổi schema?
