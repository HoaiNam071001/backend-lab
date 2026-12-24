| Cách | Lỗi có ra ngoài | Lời gọi thừa | Client chờ |
|---|---|---|---|
| WaitGroup, ghi log | Không | 4 | 300 ms |
| errgroup, không ctx | Có | 4 | 300 ms |
| errgroup.WithContext | Có | 0 | 30 ms |

Ba bản khác nhau đúng vài ký tự, và cả ba đều qua được test nếu test chỉ thử trường hợp mọi thứ thành công.
