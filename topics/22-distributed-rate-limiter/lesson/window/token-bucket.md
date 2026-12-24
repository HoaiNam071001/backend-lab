Tưởng tượng một cái xô chứa tối đa 20 token. Mỗi giây có người rót thêm 100 token, đầy thì tràn bỏ. Mỗi request lấy một token, hết token thì bị từ chối.

```go
tokens = min(size, tokens + thời_gian_trôi_qua * rate)
if tokens < 1 { return false }
tokens--
```

👉 Giây đông nhất **39** request, chỉ nhớ **2 con số**.

Vì sao chỉ 39 mà không phải 100? Khách dồn hết vào 0,2 giây. Xô có sẵn 20 token, trong 0,2 giây rót thêm được 20. Ai gửi đều đặn thì vẫn đủ 100 mỗi giây.

**Cỡ xô** chính là "được dồn dập tới mức nào", tách riêng khỏi tốc độ trung bình. Đây là lý do Stripe và AWS dùng kiểu này.
