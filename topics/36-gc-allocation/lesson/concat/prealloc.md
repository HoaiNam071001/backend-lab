```go
var sb strings.Builder
sb.Grow(len(rows) * 41)      // biết trước chừng bao nhiêu thì xin luôn một lần
```

👉 **0,2 MB**, bằng đúng kích thước file. Chỉ **2 lần** xin bộ nhớ.

Với slice thì là:

```go
ids := make([]int64, 0, len(rows))
```

Ước lượng thiếu cũng không sao, nó tự lớn thêm. Đây là tối ưu rẻ nhất trong Go: một dòng, không làm code khó đọc hơn.
