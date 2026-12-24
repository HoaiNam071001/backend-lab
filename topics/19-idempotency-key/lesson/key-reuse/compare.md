| Cách | Gọi lại thật | Cùng key, khác tiền |
|---|---|---|
| Không so nội dung | Trả kết quả cũ | 200 OK, **mất khoản 500** |
| So hash | Trả kết quả cũ | 422, client biết ngay |

Chỉ thêm một cột và một phép so sánh. Đây là phần hay bị bỏ quên nhất khi tự viết idempotency key.
