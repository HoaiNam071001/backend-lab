```go
func total(v any) int64 { ... }

total(newMoneyValue(5))      // không có dấu & nào
```

👉 Vẫn **1 triệu object**, khoảng 35 ns mỗi lần.

Biến kiểu `any` (hay interface bất kỳ) chỉ chứa được **con trỏ** tới dữ liệu. Đưa một struct vào là compiler phải tìm chỗ để struct đó, và khi không chứng minh được hàm kia chỉ dùng tạm thì chỗ đó là heap.

Đây là lý do `fmt.Sprintf`, `log.Printf`, `map[string]any` tốn hơn vẻ ngoài: mọi tham số đều là `any`.
