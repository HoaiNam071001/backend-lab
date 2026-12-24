```go
type deposited struct {
    Amount int `json:"amount"` // đồng
}
```

👉 100 sự kiện, 30 cái kiểu cũ: ra 3.501.500, **thiếu 1.498.500 đồng**.

Không lỗi, không cảnh báo. Đổi tên trường thì ít ra còn thấy số 0. Đổi **ý nghĩa** mà giữ nguyên tên là kiểu thay đổi nguy hiểm nhất.
