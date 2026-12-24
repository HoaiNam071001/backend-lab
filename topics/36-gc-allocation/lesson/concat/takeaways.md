### Cần nhớ

- Nối vài chuỗi trên **một dòng** (`a + b + c`) thì cứ dùng `+`. Compiler gộp thành một lần xin.
- Nối **trong vòng lặp** thì dùng `strings.Builder`.
- Biết số phần tử thì `make([]T, 0, n)`.
- Đang ghi ra file hay HTTP thì khỏi ghép chuỗi: ghi thẳng vào `bufio.Writer`.

### Đo trong dự án của bạn

```bash
go test -bench . -benchmem ./topics/36-gc-allocation/
```

`B/op` là số byte xin mỗi lần, `allocs/op` là số lần xin. Hai số này ổn định hơn `ns/op` nhiều, rất hợp để chặn trong CI.

### Câu hỏi phỏng vấn hay gặp

- Vì sao `s += x` trong vòng lặp là O(n²)?
- `append` lớn dần thế nào? Vì sao tính trung bình vẫn là O(1)?
