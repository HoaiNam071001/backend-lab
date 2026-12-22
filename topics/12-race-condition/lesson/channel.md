```go
inc := make(chan struct{}, 256)
done := make(chan int64)

// MỘT goroutine duy nhất sở hữu c
go func() {
    var c int64
    for range inc {   // nhận từng yêu cầu, xử lý lần lượt
        c++
    }
    done <- c
}()

// các goroutine khác KHÔNG đụng vào c, chỉ gửi yêu cầu:
inc <- struct{}{}
```

```timeline
{
  "title": "Một goroutine sở hữu c, người khác chỉ gửi yêu cầu",
  "lanes": ["Goroutine A", "Goroutine B", "Chủ sở hữu"],
  "mem": {"c": 5, "hàng đợi": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "inc <- {}", "set": {"hàng đợi": 1}, "note": "A không đụng vào c, chỉ bỏ yêu cầu vào channel."},
    {"lane": 1, "kind": "send", "text": "inc <- {}", "set": {"hàng đợi": 2}},
    {"lane": 2, "kind": "write", "text": "nhận, c++", "set": {"c": 6, "hàng đợi": 1}, "note": "Chủ sở hữu xử lý từng yêu cầu một, lần lượt."},
    {"lane": 2, "kind": "write", "text": "nhận, c++", "set": {"c": 7, "hàng đợi": 0}}
  ],
  "end": {"ok": true, "text": "c = 7: đúng. Mỗi lần cộng tốn thêm một lần gửi qua channel."}
}
```

**Ý tưởng:** câu nổi tiếng của Go: *"Đừng giao tiếp bằng cách chia sẻ bộ nhớ; hãy chia sẻ bộ nhớ bằng cách giao tiếp."* Chỉ một goroutine được chạm vào `c`, nên không thể có race.

| Ưu | Nhược |
|---|---|
| Không cần nghĩ về khóa; trạng thái có đúng một chủ | Chậm nhất khi chỉ để đếm: mỗi lần cộng là một lần gửi qua channel |
| Dễ ghép với `select`, timeout, hủy, gom lô | Thêm một goroutine phải quản lý vòng đời (đóng channel, chờ kết thúc) |

**Dùng khi:** trạng thái phức tạp cần xử lý tuần tự (mô hình actor), hoặc cần chuyển dữ liệu giữa các bước xử lý. Không nên dùng chỉ để đếm.
