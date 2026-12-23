```go
queue = append(queue, req)      // nhận hết, "để đó làm sau"
```

Không từ chối ai, nghe rất tử tế. 👉 Bấm **Chạy**. Lần đo mẫu trong 1,5 giây:

- Nhận 1.498 request, chỉ **278** xong kịp hạn.
- **1.220** request xong trễ, client đã bỏ đi.
- Hàng đợi dài tới 760, và cứ dài thêm.

Đổi **Thời gian nhận tải** thành 3.000 ms: số request kịp hạn **vẫn khoảng 276**. Chạy lâu gấp đôi mà không phục vụ thêm được ai, vì từ một lúc nào đó mọi việc lấy ra khỏi hàng đều đã quá hạn.

Trong Go, hàng đợi không giới hạn thường núp dưới dạng: `go handle(req)` không giới hạn, slice cứ `append`, hoặc channel với bộ đệm khổng lồ "cho chắc".
