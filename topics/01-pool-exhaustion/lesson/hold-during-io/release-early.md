```go
pool.QueryRow(ctx, "SELECT email ...").Scan(&email)  // mượn, trả ngay
callPaymentAPI(ctx)                                  // không giữ gì cả
pool.Exec(ctx, "INSERT INTO orders ...")             // mượn, trả ngay
```

```timeline
{
  "title": "Cùng 1 connection, nhưng trả sớm",
  "lanes": ["Request 1", "Request 2"],
  "mem": {"connection rảnh": 1, "đồng hồ": "0 ms"},
  "steps": [
    {"lane": 0, "kind": "read", "text": "SELECT, trả conn", "set": {"đồng hồ": "1 ms"}, "note": "Mượn 1 ms rồi trả."},
    {"lane": 1, "kind": "read", "text": "SELECT, trả conn", "set": {"đồng hồ": "2 ms"}, "note": "Request 2 dùng ngay connection vừa trả."},
    {"lane": 0, "kind": "info", "text": "gọi API 100 ms"},
    {"lane": 1, "kind": "info", "text": "gọi API 100 ms", "note": "Cả hai chờ API song song, không ai giữ connection."},
    {"lane": 0, "kind": "write", "text": "INSERT, trả conn", "set": {"đồng hồ": "102 ms"}},
    {"lane": 1, "kind": "write", "text": "INSERT, trả conn", "set": {"đồng hồ": "103 ms"}}
  ],
  "end": {"ok": true, "text": "Hai request xong gần như cùng lúc, chỉ với 1 connection"}
}
```

**Ý tưởng:** connection chỉ dùng cho SQL. Mọi thứ khác (HTTP, gửi mail, tính toán nặng) làm khi **không** giữ connection.

Lần đo mẫu: vẫn pool 5 connection, cả 60 request xong, p99 khoảng **118 ms**.

| Ưu | Nhược |
|---|---|
| Pool nhỏ vẫn chịu được tải lớn | Đọc và ghi không còn nằm trong một transaction |
| Khóa dòng được giữ rất ngắn | Dữ liệu có thể đã đổi trong lúc gọi API |

**Cẩn thận với nhược điểm:** nếu việc ghi dựa trên cái đã đọc (ví dụ số dư), hãy kiểm tra lại lúc ghi bằng version hoặc `UPDATE ... WHERE` (chủ đề 13). Nếu API là thanh toán, cần thêm idempotency key (chủ đề 19) vì có thể lỗi giữa chừng.
