```go
if err := ship(order); err != nil {
    return err      // khách thấy "đặt hàng thất bại"
}
```

👉 Bấm **Chạy**: 200 đơn, **24 khách mất tiền mà không có hàng**. 24 món nằm trong kho mà không ai mua được.

Code này nhìn rất bình thường. Có xử lý lỗi, có trả lỗi cho khách. Chỉ thiếu một câu hỏi: *lúc trả lỗi thì những bước trước đã làm gì rồi?*
