Ghi tên mình vào khóa, trước khi xóa thì xem lại:

```go
if redis.Get(key) == toi {
    redis.Del(key)
}
```

👉 Còn **13 lần**. Hiếm hơn 40 lần, và vì vậy khó tìm hơn 40 lần.

Khóa hết hạn **đúng vào giữa** `GET` và `DEL`. Hai lệnh thì có khe hở, y như bài rate limiter ở chủ đề 22.
