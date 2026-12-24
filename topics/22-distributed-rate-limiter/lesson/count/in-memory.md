```go
counter[khach]++        // biến trong RAM của từng server
```

👉 Lọt **800** request, gấp **8 lần**. Đúng bằng số server: mỗi server cho qua 100 mà không biết 7 server kia cũng vậy.

Chia đều (mỗi server 100/8) cũng không ổn: load balancer không chia đều, và số server thay đổi khi tự động co giãn.
