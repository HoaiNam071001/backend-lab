```go
var pool = sync.Pool{New: func() any {
    return bytes.NewBuffer(make([]byte, 0, 64*1024))
}}

buf := pool.Get().(*bytes.Buffer)
buf.Reset()                  // rửa trước khi dùng
defer pool.Put(buf)
render(buf, user)
```

👉 Lần đo mẫu: gần 0 KB mỗi request, GC **không chạy lần nào**, xong trong khoảng 1 ms thay vì 299.

**Vì sao `Reset` lúc lấy ra, không phải lúc trả vào?** Lúc lấy ra thì luôn chắc chắn, dù ai đó trả vào mà quên rửa.

**Hai lỗi hay gặp khác:**

- Trả `buf.Bytes()` ra ngoài hàm rồi `Put` buffer. Slice đó trỏ vào chính buffer đã trả, người sau ghi đè lên. Phải chép ra trước.
- Một request khổng lồ làm buffer phình lên 50 MB rồi trả vào giỏ. Trước khi `Put`, buffer quá lớn thì bỏ đi:

```go
if buf.Cap() <= 256*1024 { pool.Put(buf) }
```
