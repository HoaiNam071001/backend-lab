```go
func handler(w http.ResponseWriter, r *http.Request) {
    ctx, cancel := context.WithTimeout(r.Context(), 300*time.Millisecond)
    defer cancel()
    user  := callUser(ctx)
    price := callPrice(ctx)
    stock := callStock(ctx)     // cả ba dùng chung một đồng hồ
}
```

**Ý tưởng:** đặt hạn **một lần** ở ngoài cùng. Mọi lời gọi bên dưới thấy cùng một thời điểm kết thúc.

`WithTimeout` lồng nhau thì hạn **sớm hơn** luôn thắng, nên tầng dưới không thể vô tình kéo dài thời gian.

Lần đo mẫu: trả lời đúng 300 ms. Nhưng nhìn cột **Lời gọi có dữ liệu thật**: chỉ **1/3**. Dịch vụ giá treo đã ăn hết thời gian, tồn kho không còn ms nào dù nó hoàn toàn khỏe mạnh.

| Ưu | Nhược |
|---|---|
| Đơn giản, luôn đúng hạn | Một dịch vụ chậm làm các dịch vụ sau chết oan |
