```go
var mu sync.Mutex
var a, b int64

// chuyển tiền
mu.Lock()
a -= x
b += x
mu.Unlock()

// kiểm toán cũng phải khóa
mu.Lock()
sum := a + b
mu.Unlock()
```

**Ý tưởng:** một khóa bao **cả hai** biến. Người đọc cũng phải lấy cùng khóa đó, nên không bao giờ thấy trạng thái nửa vời.

**Điểm cần nhớ:** người đọc mà quên khóa thì vẫn sai. Mọi chỗ chạm vào `a` hoặc `b` đều phải đi qua `mu`.

**Cái giá:** kiểm toán phải tranh khóa với người chuyển tiền. Khi chạy, để ý số **Lần kiểm tra** rất thấp so với bản atomic.Pointer: kiểm toán phần lớn thời gian đứng chờ.
