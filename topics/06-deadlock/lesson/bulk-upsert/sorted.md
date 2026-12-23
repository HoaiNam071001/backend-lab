```go
keys := slices.Sorted(maps.Keys(batch))
for _, page := range keys {
    tx.Exec(ctx, upsertOne, page)
}
```

**Ý tưởng:** đúng bài học trước, áp dụng cho nhiều dòng: ai cũng khóa theo thứ tự chữ cái.

Lần đo mẫu: 0 batch bị hủy, khoảng 50 ms.

| Ưu | Nhược |
|---|---|
| Thêm một dòng code | Vẫn 100 lượt đi về cho mỗi batch, khóa bị giữ suốt thời gian đó |

**Lưu ý:** mọi worker phải sắp xếp **giống nhau**. Một service sắp theo chữ cái, service khác sắp theo `id` thì vẫn deadlock.
