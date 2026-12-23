### Cần nhớ

1. Deadlock cần đủ: giữ một khóa **trong lúc** chờ khóa khác, theo **vòng tròn**.
2. Cách phòng tốt nhất: khóa theo một thứ tự cố định (thường là `id` tăng dần).
3. Giữ transaction ngắn. Càng ngắn càng ít cơ hội đụng nhau.
4. Vẫn nên có retry cho 40P01 vì hệ thống lớn khó kiểm soát hết.

### Phân biệt các tình huống "treo"

| Tình huống | Dấu hiệu | Tự hết không? |
|---|---|---|
| Deadlock trong Postgres | Lỗi 40P01, log ghi `deadlock detected` | Có, sau khoảng 1 giây |
| Chờ khóa lâu | Không lỗi, `pg_stat_activity` có `wait_event_type = Lock` | Khi người giữ khóa commit |
| Kẹt connection pool (chủ đề 01) | DB rảnh, app timeout | Không |
| Deadlock mutex trong Go | Goroutine kẹt ở `sync.Mutex.Lock` | Không, phải khởi động lại |

### Câu hỏi phỏng vấn hay gặp

- Kể một deadlock bạn từng gặp và cách tìm ra nó.
- Vì sao khóa cùng thứ tự thì không thể deadlock?
- Tăng `deadlock_timeout` có làm giảm deadlock không? (Không, chỉ phát hiện muộn hơn.)
