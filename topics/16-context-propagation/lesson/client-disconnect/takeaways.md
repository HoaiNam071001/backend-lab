### Quy ước dùng context

- `ctx` là tham số **đầu tiên**, tên là `ctx`. Không cất trong struct.
- `context.Background()` chỉ dùng trong `main`, test, và lúc khởi động.
- Luôn `defer cancel()` sau `WithTimeout`, `WithCancel`.
- `ctx.Value` chỉ để chở dữ liệu đi kèm request như trace ID, không phải để truyền tham số.

### Phân biệt hai lỗi

| Lỗi | Nghĩa là | Nên làm |
|---|---|---|
| `context.Canceled` | Người gọi đã bỏ đi | Không báo động, thường ghi log mức thấp |
| `context.DeadlineExceeded` | Hết giờ | Đáng quan tâm: có thứ gì đó chậm |

Linter `contextcheck` và `noctx` bắt được nhiều chỗ quên truyền (repo này đã bật sẵn).

### Câu hỏi phỏng vấn hay gặp

- Hủy context có dừng được goroutine ngay không?
- Người dùng đóng trình duyệt, query đang chạy ở Postgres có dừng không? Cần điều kiện gì?
