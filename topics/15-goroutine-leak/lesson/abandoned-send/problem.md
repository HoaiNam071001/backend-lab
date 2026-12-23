Handler gọi một dịch vụ hay bị chậm, nên bạn cho nó chạy trong goroutine và chỉ chờ tối đa 10 ms:

```go
ch := make(chan string)
go func() { ch <- slowService() }()

select {
case r := <-ch:
    return r, nil
case <-ctx.Done():
    return "", ctx.Err()      // hết giờ, trả lỗi
}
```

Người dùng nhận lỗi đúng hạn, trông rất ổn. Nhưng goroutine kia thì sao?

```timeline
{
  "title": "Handler bỏ đi, goroutine kẹt lại",
  "lanes": ["Handler", "Goroutine gọi dịch vụ"],
  "mem": {"goroutine đang sống": 1},
  "steps": [
    {"lane": 0, "kind": "info", "text": "go func()", "set": {"goroutine đang sống": 2}},
    {"lane": 1, "kind": "wait", "text": "gọi dịch vụ, 50 ms"},
    {"lane": 0, "kind": "fail", "text": "hết 10 ms, trả lỗi", "set": {"goroutine đang sống": 1}, "note": "Handler kết thúc. Từ giờ không còn ai nhận từ ch."},
    {"lane": 1, "kind": "wait", "text": "ch <- kết quả … chờ", "note": "Channel không có bộ đệm: gửi phải có người nhận. Không ai nhận nữa, nên nó đứng đây vĩnh viễn."}
  ],
  "end": {"ok": false, "text": "Mỗi request hết giờ để lại một goroutine không bao giờ chết"}
}
```

Go **không** tự dọn goroutine bị kẹt. Bộ dọn rác chỉ dọn bộ nhớ không ai dùng, mà goroutine kẹt vẫn được tính là đang dùng, cùng với mọi thứ nó giữ.

**Ở production:** bộ nhớ tăng đều như bậc thang, vài ngày thì hết và bị khởi động lại. Càng nhiều request hết giờ càng rò nhanh, nên hay bùng lên đúng lúc hệ thống đang gặp sự cố.
