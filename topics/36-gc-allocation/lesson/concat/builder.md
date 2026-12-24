```go
var sb strings.Builder
for _, r := range rows {
    sb.WriteString(r.String())
}
return sb.String()
```

👉 **0,9 MB**, 24 lần xin, 1 ms. Không có lần GC nào.

`Builder` giữ một vùng nhớ **rộng hơn cần thiết**, đầy thì đổi sang vùng lớn hơn hẳn. Chép lại chỉ xảy ra vài chục lần thay vì 5.000 lần. `append` của slice cũng làm đúng như vậy.
