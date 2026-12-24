```go
box := seal(masterKey, document)
```

👉 Phải giải mã và mã hóa lại cả **125 MB**. Trong bài mất khoảng 116 ms vì mọi thứ nằm trong RAM. Dữ liệu gấp đôi thì gấp đôi thời gian.

Hai vấn đề nữa ngoài tốc độ:

- Khóa chính phải có mặt trên **mọi** server cần đọc tài liệu. Nhiều chỗ để, nhiều chỗ lộ.
- Lộ một khóa là mất **cả kho**.
