```go
for r := range queue {
    handle(r)                 // tới lượt là làm, không hỏi gì
}
```

👉 Bấm **Chạy**. 2.000 request, chỉ **276 khách** được phục vụ kịp. **1.724 lần** làm xong thì khách đã đi: 86% công sức đổ bỏ.

Chạy lâu gấp đôi, số khách được phục vụ **gần như không tăng**. Hàng đã dài quá 300 ms là từ đó mọi người đều trễ.
