```go
func handler(w http.ResponseWriter, r *http.Request) {
    report, err := svc.Build(r.Context())          // lấy từ request
    ...
}
func (s *Service) Build(ctx context.Context) (Report, error) {
    for _, part := range parts {
        if err := ctx.Err(); err != nil {          // vòng lặp tính toán: tự kiểm tra
            return Report{}, err
        }
        s.repo.Load(ctx, part)                     // I/O: truyền xuống
    }
}
```

**Ý tưởng:** một sợi dây duy nhất từ request xuống tận query. Giật ở trên thì mọi tầng đều biết.

- Thư viện I/O (`pgx`, `net/http`, `go-redis`) đã tự nghe `ctx`. pgx còn báo Postgres hủy câu query đang chạy.
- Vòng lặp tính toán thì tự gọi `ctx.Err()` mỗi vòng.
- Thay `time.Sleep(d)` bằng `select` giữa timer và `ctx.Done()`.

Lần đo mẫu: 0 bước thừa, server dừng sau khoảng 7 ms.

**Lưu ý với việc ghi dữ liệu:** dừng giữa chừng một chuỗi ghi có thể để lại dữ liệu dở dang. Hãy bọc trong transaction để hủy là hoàn tác hết.
