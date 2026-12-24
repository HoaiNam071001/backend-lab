```go
wait := 50 * time.Millisecond << attempt      // 50, 100, 200, 400, 800, tối đa 1000
time.Sleep(wait)
```

**Exponential backoff**: mỗi lần lỗi thì chờ lâu gấp đôi. Nghe rất hợp lý.

👉 Bấm **Chạy** rồi mở nhật ký:

```
t =   50 ms: 480 request trong 10 ms
t =  150 ms: 478 request trong 10 ms
t =  350 ms: 458 request trong 10 ms
t =  750 ms: 438 request trong 10 ms
```

Số request giảm từ 900.000 xuống 3.170. Nhưng **378 người vẫn bỏ cuộc**.

Vì cả 500 người bắt đầu cùng lúc và chờ **đúng bằng nhau**, họ luôn quay lại cùng lúc. Giữa hai đợt, server ngồi không. Như cả lớp hẹn nhau "10 phút nữa quay lại căng tin": lần sau vẫn đông y như vậy.
