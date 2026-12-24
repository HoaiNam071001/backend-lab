Trước mỗi bước, trong database đã có một dòng ghi "đơn này đang ở bước nào". Cả saga là một bảng nhỏ:

```go
var flow = map[string]struct{ ok, fail string }{
    "reserve": {"charge", "cancelled"},
    "charge":  {"ship", "release"},
    "ship":    {"completed", "refund"},   // lỗi thì rẽ sang hoàn tiền
    "refund":  {"release", ""},
    "release": {"cancelled", ""},
}
```

Làm xong một bước thì ghi bước kế tiếp. Server bật lại thì tìm những đơn dở dang và chạy tiếp:

```sql
SELECT order_id FROM sagas WHERE step NOT IN ('completed', 'cancelled')
```

👉 Vẫn chết **8 lần**, nhưng **0 khách** mất tiền. Số đơn giao được còn tăng từ 176 lên **180**, vì đơn bị ngắt giữa chừng được làm nốt chứ không bỏ.

Hai điều bắt buộc:

- **Mỗi bước phải gọi lại được.** Server có thể chết sau khi trừ tiền mà chưa kịp ghi nhật ký. Chạy lại là gọi trừ tiền lần nữa, và dịch vụ ví phải nhận ra "đơn này trừ rồi" (chủ đề 19).
- **Bước hoàn lại không được phép bỏ cuộc.** Hoàn tiền lỗi thì thử lại tới khi được. Quá nhiều lần thì báo người vào xử lý.
