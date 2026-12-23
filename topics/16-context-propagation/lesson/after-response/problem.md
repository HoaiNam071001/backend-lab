Học xong hai bài trước, bạn truyền `r.Context()` khắp nơi. Rồi gặp tình huống ngược lại: có việc cần làm **sau khi** đã trả lời.

```go
func handler(w http.ResponseWriter, r *http.Request) {
    ...
    go audit.Write(r.Context(), event)   // ghi log ở nền, khỏi bắt khách chờ
    fmt.Fprintln(w, "ok")
}
```

```timeline
{
  "title": "Handler trả lời xong thì context bị hủy",
  "lanes": ["Handler", "Goroutine ghi log"],
  "mem": {"r.Context()": "còn sống", "audit log": 0},
  "steps": [
    {"lane": 0, "kind": "info", "text": "go audit.Write(...)"},
    {"lane": 1, "kind": "info", "text": "bắt đầu ghi, cần 30 ms"},
    {"lane": 0, "kind": "ok", "text": "trả 200, return", "set": {"r.Context()": "đã hủy"}, "note": "net/http hủy context ngay khi handler return, kể cả khi mọi thứ thành công."},
    {"lane": 1, "kind": "fail", "text": "lỗi: context canceled", "note": "Client nhận 200 OK, còn audit log thì mất."}
  ],
  "end": {"ok": false, "text": "Không có audit log nào được ghi"}
}
```

**Vì sao khó thấy:** nếu ghi log rất nhanh, đôi khi nó kịp xong trước. Ở máy mình thì đúng, lên production thỉnh thoảng mất.
