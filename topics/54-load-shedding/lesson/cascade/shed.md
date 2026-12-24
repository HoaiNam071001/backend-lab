```go
if len(queue) >= limit {
    return 503                // máy tự biết sức mình
}
```

**Ý tưởng:** mỗi máy **tự bảo vệ mình**. Phần làm không nổi thì từ chối ngay, thay vì ôm hết rồi chết.

👉 Ba máy sống tới cuối. **89% request** được phục vụ, 10% bị từ chối. So với bản kia: 32%, rồi về 0.

Từ chối 10% để giữ 89% là một cuộc trao đổi rất hời.

**Load balancer cần phân biệt hai chuyện:** máy trả `503` vì đông thì vẫn khỏe, đừng rút nó ra. Rút ra là tự tay tạo domino.
