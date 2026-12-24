```go
v, ok := cache.Get(key)
if !ok {
    v = db.Query(...)      // 0,3 giây
    cache.Set(key, v, time.Second)
}
```

👉 Có lúc **300 câu** cùng chạy. Tổng cộng 1.800 câu trong 10 giây, trong khi 7 câu là đủ.

Công thức dễ nhớ: số query dồn lại = **request mỗi giây × thời gian tính lại**. Thử 5.000 request mỗi giây: **1.500 câu** cùng lúc.

Bài này giả sử database vẫn chạy đúng 0,3 giây. Ngoài đời, 300 câu cùng lúc làm mỗi câu chậm đi, nên càng nhiều người dồn thêm vào.
