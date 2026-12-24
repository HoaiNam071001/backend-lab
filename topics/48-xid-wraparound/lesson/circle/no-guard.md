Phép so sánh của Postgres chỉ có một dòng:

```go
func older(a, b xid) bool { return int16(a-b) < 0 }
```

👉 Ghi 50.000 dòng, **17.232 dòng cũ nhất biến mất**. Chúng vẫn nằm trên đĩa, chỉ là không ai thấy.

Postgres thật **không** để chuyện này xảy ra. Nó làm như bước tiếp theo.
