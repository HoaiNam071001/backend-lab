Postgres theo dõi cả những gì bạn **đã đọc**. Bob quyết định dựa trên con số mà Alice vừa làm sai đi, nên Bob bị hủy.

👉 Sai 0 vòng, 20 lỗi `40001`, 20 lần thử lại. Lần sau Bob đọc thấy chỉ còn 1 người, nên không nghỉ nữa.

Lưu ý: **mọi** transaction liên quan đều phải chạy ở `SERIALIZABLE`. Một chỗ quên là mất tác dụng.
