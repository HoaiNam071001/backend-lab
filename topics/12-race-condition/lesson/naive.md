```go
var c int64

for g := 0; g < 100; g++ {
    go func() {
        for i := 0; i < 1000; i++ {
            tmp := c          // bước 1: đọc
            runtime.Gosched() // nhường CPU, chỉ để lỗi lộ rõ hơn
            c = tmp + 1       // bước 2: ghi, có thể đè lên kết quả của goroutine khác
        }
    }()
}
```

**Vì sao sai:** không có gì ngăn goroutine khác chen vào giữa lúc đọc và lúc ghi. Ai ghi sau sẽ đè mất phần cộng của người ghi trước.

`runtime.Gosched()` không tạo ra lỗi. Nó chỉ làm cửa sổ giữa đọc và ghi rộng hơn để bạn thấy rõ. Bỏ nó đi (đặt tham số "Mở rộng cửa sổ race" = 0) thì vẫn mất, chỉ ít hơn và khó đoán hơn.

**Cách phát hiện trong code thật:** chạy test với `go test -race`. Race detector sẽ chỉ ra đúng dòng `c = tmp + 1`.

👉 Bấm **Chạy** bên dưới: kết quả sẽ nhỏ hơn 100.000, và mỗi lần chạy ra một số khác.
