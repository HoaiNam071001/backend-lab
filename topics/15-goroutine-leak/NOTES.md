# Ghi chú: Rò rỉ goroutine

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Goroutine bị kẹt ở một thao tác channel không ai đáp lại. Go không tự dọn. Bộ nhớ tăng đều tới khi bị khởi động lại.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/15-goroutine-leak/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Hết timeout, goroutine kẹt**: 1.000 request, timeout 10 ms, dịch vụ 50 ms.

| Cách | Goroutine rò | Stack tăng thêm |
|---|---|---|
| Channel không đệm | 1.000 | khoảng 12 MB |
| Channel đệm 1 | 0 | 0 |
| select với ctx.Done() | 0 | 0 |

**Quên đóng channel**: 100 batch × 4 worker.

| Cách | Goroutine rò |
|---|---|
| Không đóng | 400 |
| Bên gửi đóng | 0 |
| Dừng bằng context | 0 |

goleak bắt bản lỗi trong `TestGoleakCatchesNaive`:

```
found unexpected goroutines:
[Goroutine 21 in state select, with ...goroutine-leak.handle.func1 on top of the stack: ...]
```

## Cách chọn và vì sao

Goroutine nào cũng phải có đường thoát: `ctx.Done()`, channel được đóng, hoặc bộ đệm đủ chỗ. goleak trong test, theo dõi `go_goroutines` ở production.

## Đánh đổi và giới hạn

- Channel đệm 1 hết rò nhưng việc thừa vẫn chạy tới cùng.
- Để thí nghiệm không làm rò thật vào server giao diện, bản lỗi có thêm một nhánh `release` để dọn sau khi đo. Vì vậy trạng thái trong profile là `select`, còn code thật sẽ là `chan send`.

## Tài liệu nên đọc

- https://github.com/uber-go/goleak
- https://pkg.go.dev/net/http/pprof
- https://go.dev/blog/pipelines

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
