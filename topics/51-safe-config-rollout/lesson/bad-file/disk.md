```go
if err := validate(file); err != nil {
    alert(err)
    if active == nil {
        active = loadLastGood("/var/lib/app/rules.json")
    }
    return
}
active = file
saveLastGood(file)      // ghi file tạm rồi rename, để không bao giờ có file ghi dở
```

👉 **100%.** Kể cả khi cho cả 50 server khởi động lại giữa sự cố.

**Bản tốt cuối cùng** (last known good) phải sống sót qua khởi động lại. Chạy với luật cũ nửa tiếng thì hơi lỗi thời. Không chạy thì mất hết.
