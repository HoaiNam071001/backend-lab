```go
cur := db.QueryRow("SELECT generation FROM active")
if cur >= myPlan { return }           // kiểm tra
// ... có thể khựng ở đây ...
db.Exec("UPDATE active SET generation = $1", myPlan)      // ghi, không nhìn lại
```

👉 Bấm **Chạy**. Kết quả cuối là **bản 2**, dù bản 5 đã được ghi thành công trước đó.

Giảm **Worker A bị khựng** xuống 100 ms: vẫn sai. Khoảng hở ngắn chỉ làm lỗi **hiếm hơn**, không làm nó biến mất. Ở AWS, hệ thống này chạy ổn rất lâu trước ngày xảy ra sự cố.
