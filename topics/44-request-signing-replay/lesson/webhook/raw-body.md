```go
body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))   // byte gốc
if !verify(r.Header.Get("X-Signature"), sign(string(body))) {
    return 401
}
json.Unmarshal(body, &event)          // kiểm tra xong mới parse
```

👉 **5/5** được nhận.

Quy tắc: **ký byte, không ký dữ liệu.** Đọc body thô, kiểm tra chữ ký, rồi mới parse.

Lợi ích thứ hai về bảo mật: dữ liệu chưa kiểm chứng không chạm tới bộ parse JSON.

**Framework hay tự parse giúp bạn.** Express cần `express.raw()` cho đúng đường dẫn webhook, Gin và Echo thì đọc `c.Request.Body` trước khi gọi `Bind`.
