```go
hash := sha256(body)
// lưu cùng key lúc giữ chỗ
if oldHash != hash {
    return 422, "key này đã dùng cho một request khác nội dung"
}
```

**Ý tưởng:** lưu dấu vân tay của nội dung lần đầu. Lần sau khác vân tay là lỗi của client, và phải nói cho họ biết ngay.

👉 Gọi lại thật vẫn nhận kết quả cũ. Khoản 500 nhận **422** và lập trình viên thấy lỗi ngay lần thử đầu tiên.

**Lưu ý:** tính hash trên những trường **có ý nghĩa** (số tiền, loại tiền, người nhận). Hash cả body thô thì chỉ cần client thêm một trường thời gian là mọi lần gọi lại đều bị từ chối oan.
