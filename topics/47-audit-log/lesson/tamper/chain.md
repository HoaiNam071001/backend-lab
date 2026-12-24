```go
row.Hash = sha256(prev.Hash, row.ID, row.Actor, row.Action)
```

Mỗi dòng đóng dấu luôn dòng trước nó. Sửa hay xóa dòng 500 thì dòng 501 không khớp nữa. Đây là **hash chain**, cũng là ý tưởng của Git và blockchain.

👉 **2 trên 4.** Còn lọt hai kiểu:

- **Xóa từ dòng 500 về cuối**: phần còn lại vẫn là một chuỗi hoàn chỉnh, chỉ ngắn hơn.
- **Tính lại hết**: công thức hash không có gì bí mật. Sửa xong thì chạy lại từ đầu tới cuối, vài mili giây.

Nhiều hệ thống dừng ở đây và tưởng đã xong.
