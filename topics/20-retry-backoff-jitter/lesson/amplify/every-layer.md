```go
// ở App, ở Gateway, và ở Order, đều có:
for range 3 {
    if err = next.Call(); err == nil { return nil }
}
```

👉 Bấm **Chạy**. 1.000 lần bấm thành **27.000 lời gọi** vào một DB đang hỏng, và người dùng vẫn thấy lỗi đủ 1.000 lần. 27 lần công sức, không được gì.

Đổi **Mỗi tầng gọi tối đa** thành 5: 5 × 5 × 5 = **125** lời gọi cho mỗi lần bấm.

Rất khó thấy khi review code, vì mỗi service nằm ở một repo và nhìn riêng thì đều hợp lý. Để ý cả retry **ẩn**: nhiều thư viện HTTP, SDK của cloud và service mesh tự retry mà bạn không biết.
