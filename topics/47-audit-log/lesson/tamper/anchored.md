Cứ mỗi giờ, gửi **hash của dòng cuối và số dòng** sang một nơi admin database không với tới:

```go
externalStore.Append(Anchor{Count: n, Head: lastHash})
```

👉 **4 trên 4.** Hai kiểu còn lọt giờ lệch với mốc bên ngoài:

```
mốc ghi 1000 dòng, database có 499 dòng
mốc ghi 1000 dòng hash 5517…, database có 1000 dòng hash dc82…
```

Vì mỗi hash đóng dấu lên **toàn bộ** quá khứ, chỉ cần giữ đúng 32 byte bên ngoài là canh được cả triệu dòng.

"Bên ngoài" có thể là: kho S3 bật Object Lock (chỉ ghi một lần), một tài khoản cloud khác, hay hệ thống log của đội bảo mật. Điều kiện duy nhất: **không cùng một người có quyền cả hai nơi**.
