| WHERE | Partition phải mở | Trang |
|---|---|---|
| Chỉ `user_id` | 12 | 38 |
| `date_trunc(created_at)` | 12 | 38 |
| Khoảng `created_at` | 1 | 4 |

Hai câu sau trả về **cùng một kết quả**, cách viết khác nhau, công việc chênh khoảng 10 lần.

Thời gian ở đây đều dưới 1 ms vì mọi thứ nằm trong RAM. Hãy nhìn số partition và số trang, đó là phần sẽ lớn lên cùng dữ liệu.
