### Cách phát hiện

| Lúc nào | Dùng gì |
|---|---|
| Trong test | [goleak](https://github.com/uber-go/goleak): `defer goleak.VerifyNone(t)` ở đầu test |
| Ở production | Vẽ biểu đồ `runtime.NumGoroutine()` (metric `go_goroutines` của Prometheus) |
| Đi tìm chỗ rò | pprof goroutine, lấy hai lần cách nhau vài phút rồi so nhóm nào tăng |

Xem `experiment_test.go` để thấy goleak bắt bản lỗi.

### Ba câu hỏi trước khi viết `go`

1. Goroutine này kết thúc **khi nào**?
2. Nếu người chờ nó bỏ đi thì sao?
3. Ai chờ nó xong lúc tắt chương trình?

Không trả lời được câu 1 thì chưa nên viết.

### Câu hỏi phỏng vấn hay gặp

- Bộ nhớ service Go tăng dần rồi bị OOM. Bạn điều tra thế nào?
- Đoạn code trên rò ở đâu? Sửa ít ký tự nhất là gì?
