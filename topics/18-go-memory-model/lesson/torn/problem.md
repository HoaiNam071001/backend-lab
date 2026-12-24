Cấu hình có hai trường luôn đi cùng nhau: `host` và `port`. Một goroutine cập nhật cấu hình mỗi khi có bản mới, nhiều goroutine khác đọc để kết nối.

```go
shared = Config{Host: "10.0.0.2", Port: 6000}     // trông như một thao tác
```

Một dòng code, nhưng CPU phải ghi **nhiều lần**, vì struct lớn hơn những gì nó ghi được trong một lượt. Người đọc có thể chen vào giữa.

```timeline
{
  "title": "Đọc giữa lúc đang ghi",
  "lanes": ["Người ghi", "Người đọc"],
  "mem": {"host": "cũ", "port": "cũ"},
  "steps": [
    {"lane": 0, "kind": "write", "text": "ghi host mới", "set": {"host": "mới"}},
    {"lane": 1, "kind": "read", "text": "đọc cả struct", "note": "Đúng lúc này: host mới, port cũ."},
    {"lane": 0, "kind": "write", "text": "ghi port mới", "set": {"port": "mới"}},
    {"lane": 1, "kind": "fail", "text": "kết nối tới host mới : port cũ"}
  ],
  "end": {"ok": false, "text": "Một cấu hình chưa từng tồn tại"}
}
```

Đây gọi là **đọc rách** (torn read). Trong Go, `string`, slice và interface bên trong cũng gồm nhiều phần (con trỏ và độ dài, hoặc kiểu và giá trị). Đọc rách chúng có thể làm sập cả chương trình, không chỉ sai dữ liệu.
