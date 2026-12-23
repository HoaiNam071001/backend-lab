```go
g, ctx := errgroup.WithContext(ctx)
g.SetLimit(50)
for _, j := range all {
    g.Go(func() error {            // đủ 50 thì chờ ở đây
        return callService(ctx, j)
    })
}
if err := g.Wait(); err != nil {   // lỗi đầu tiên
    return err
}
```

**Ý tưởng:** giống semaphore, nhưng có sẵn hai thứ mà bạn hay quên:

- **Gom lỗi:** `Wait` trả về lỗi đầu tiên.
- **Hủy phần còn lại:** một việc lỗi thì `ctx` bị hủy, các việc khác biết để dừng sớm.

| Ưu | Nhược |
|---|---|
| Ngắn nhất và khó sai nhất | Thêm thư viện `golang.org/x/sync` |
| | Một việc lỗi là hủy tất cả. Nếu muốn làm tiếp phần còn lại thì tự gom lỗi, đừng `return err` |

**Đây là lựa chọn mặc định cho "làm N việc rồi chờ xong".**
