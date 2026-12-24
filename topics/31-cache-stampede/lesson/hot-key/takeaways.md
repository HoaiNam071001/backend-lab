### Cần nhớ

- Trước khi cache thứ gì, hỏi: **lúc nó hết hạn thì bao nhiêu người cùng lao vào?**
- Bắt đầu bằng singleflight. Số liệu cũ một chút không sao thì thêm "trả bản cũ".

### Lúc nguy hiểm nhất

Không phải lúc một key hết hạn, mà là lúc **cả Redis khởi động lại** và mọi key cùng biến mất. Hãy hỏi: database có chịu nổi vài phút không có cache không? Nếu không thì cần giới hạn số query đồng thời, và từ chối phần dư (chủ đề 54).

### Câu hỏi phỏng vấn hay gặp

- Cache stampede là gì? Kể ba cách chống.
- Singleflight và khóa phân tán khác nhau ở đâu? Khi nào cần cái sau?
