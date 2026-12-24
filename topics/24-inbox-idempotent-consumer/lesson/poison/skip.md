```go
if err := handle(msg); err != nil {
    log.Println(err)     // rồi đi tiếp
}
```

👉 Xong trong 2 giây, nhưng **bỏ mất 14 message**. 13 cái trong đó chỉ cần thử lại là được.

Log thì có đấy, nhưng ai đọc log của ngày hôm qua?
