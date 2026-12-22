```go
var a, b atomic.Int64

// chuyển x từ A sang B
a.Add(-x)   // mỗi dòng là nguyên tử...
b.Add(x)    // ...nhưng giữa hai dòng là một khe hở

// kiểm toán
sum := a.Load() + b.Load()   // có thể đọc đúng vào khe hở
```

**Vì sao sai:** hai lệnh atomic liền nhau **không** tạo thành một thao tác nguyên tử. Không có gì giữ cho "trừ A" và "cộng B" xảy ra cùng lúc trong mắt người khác.

👉 Bấm **Chạy**: tổng cuối vẫn là 1.000, nhưng phần lớn các lần kiểm tra giữa chừng thấy sai (lần đo trên máy M1 Pro: khoảng 90%).
