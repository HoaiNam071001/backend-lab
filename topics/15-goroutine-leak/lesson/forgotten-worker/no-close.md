```go
for range workers {
    go func() {
        for j := range jobs {     // chờ mãi nếu jobs không bị đóng
            results <- handle(j)
        }
    }()
}
for _, it := range items { jobs <- it }
// thiếu close(jobs)
```

👉 Bấm **Chạy**. 2.000 việc xong đủ, nhưng còn **400 goroutine** kẹt lại, đúng bằng 100 batch × 4 worker.
