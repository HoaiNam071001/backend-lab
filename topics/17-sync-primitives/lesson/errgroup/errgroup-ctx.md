```go
g, gctx := errgroup.WithContext(ctx)
for _, s := range services {
    g.Go(func() error { return s.Call(gctx) })   // gctx, không phải ctx
}
return g.Wait()
```

```timeline
{
  "title": "Một cái lỗi, tất cả dừng",
  "lanes": ["errgroup", "Thanh toán", "Kho", "Vận chuyển"],
  "mem": {"gctx": "còn sống"},
  "steps": [
    {"lane": 0, "kind": "send", "text": "gọi cả ba với gctx"},
    {"lane": 1, "kind": "fail", "text": "trả lỗi 500"},
    {"lane": 0, "kind": "info", "text": "hủy gctx", "set": {"gctx": "đã hủy"}},
    {"lane": 2, "kind": "ok", "text": "thấy ctx hủy, dừng"},
    {"lane": 3, "kind": "ok", "text": "thấy ctx hủy, dừng"},
    {"lane": 0, "kind": "ok", "text": "Wait trả lỗi 500"}
  ],
  "end": {"ok": true, "text": "Client biết sau 30 ms"}
}
```

👉 Lần đo mẫu: client chờ **30 ms** thay vì 300, không có lời gọi nào làm thừa.

**Hai lỗi hay gặp:**

- Viết nhầm `ctx` thay vì `gctx` bên trong `g.Go`. Code vẫn chạy, chỉ là không cái nào dừng sớm.
- Dùng `gctx` **sau** `g.Wait()`. Khi `Wait` trả về thì `gctx` đã bị hủy, kể cả khi mọi thứ thành công. Việc sau đó phải dùng `ctx` gốc.
