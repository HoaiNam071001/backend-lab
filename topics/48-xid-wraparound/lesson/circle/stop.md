Khi dòng cũ nhất sắp ra khỏi nửa vòng, Postgres **ngừng phát số mới**. Đọc vẫn được, ghi thì lỗi:

```
ERROR: database is not accepting commands to avoid wraparound data loss in database "app"
```

👉 Không mất dòng nào. Nhưng **18.232 lần ghi bị từ chối**.

Với người dùng thì đây là sập. Năm 2015, Sentry gặp đúng tình huống này và ngừng hoạt động gần hết một ngày làm việc.

Trên Postgres 16, bạn được cảnh báo trong log khi còn khoảng 40 triệu số, và bị chặn khi còn khoảng 3 triệu.
