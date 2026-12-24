### Bài học rộng hơn

Vấn đề này không riêng của app điện thoại. Lúc deploy cuốn chiếu, server bản cũ và bản mới **cùng chạy** trong vài phút. Bản cũ đọc một dòng, giải mã JSON, ghi lại: trường mới bay mất. Tin nhắn trong queue cũng vậy.

Nên khi thêm trường, hỏi hai câu:

1. Ai đọc mà không hiểu nó? Họ có hỏng không?
2. Ai **đọc rồi ghi lại** mà không hiểu nó? Họ có làm mất không?

### Quy tắc bền vững

> Khắt khe với thứ mình gửi đi, rộng lượng với thứ mình nhận vào.

Gặp trường lạ thì bỏ qua, đừng báo lỗi. Và nếu phải ghi lại thì giữ nguyên nó.

### Câu hỏi phỏng vấn hay gặp

- `PUT` khác `PATCH` thế nào? Khi nào khác biệt đó làm mất dữ liệu?
- Trong Go, làm sao phân biệt "không gửi" với "gửi chuỗi rỗng"? (Dùng con trỏ `*string`: không gửi là `nil`. Muốn phân biệt cả `null` thì cần kiểu riêng.)
