Không cần vòng. Với mỗi key, **chấm điểm từng máy** và chọn máy cao điểm nhất:

```go
for _, n := range nodes {
    if s := mix(hash(key), n.id); s > best {
        best, chosen = s, n
    }
}
```

👉 Dời đúng **20%**, chia đều nhất trong bốn cách.

Vì sao thêm máy mà ít phải dời? Điểm của các máy cũ **không đổi**. Key chỉ chuyển nhà khi máy mới được điểm cao hơn cả người thắng cũ, xác suất là 1/5.

| Ưu | Nhược |
|---|---|
| Vài dòng code, không phải lưu gì | Mỗi lần tra phải tính với **mọi** máy: 1.000 máy thì chậm |
| Hạng nhì, hạng ba chính là chỗ đặt bản sao | |
