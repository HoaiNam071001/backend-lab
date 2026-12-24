### Cần nhớ

- Khóa có hạn **không đảm bảo** chỉ một người làm. Nó chỉ làm cho chuyện hai người cùng làm trở nên hiếm.
- Phải hỏi: **hai người cùng làm thì sao?**

| Hậu quả | Dùng gì |
|---|---|
| Chỉ tốn công (gửi hai báo cáo giống nhau) | Khóa Redis là đủ |
| Sai dữ liệu, sai tiền | Phải có fencing token, hoặc ràng buộc trong database |

### Đã có Postgres thì khỏi cần Redis

`SELECT ... FOR UPDATE` hoặc `pg_advisory_xact_lock` giữ khóa bằng chính transaction. Transaction chết thì khóa tự nhả, và lần ghi cũng tự hủy theo. Không có khe hở nào ở trên.

### Redlock

Thuật toán khóa trên 5 Redis độc lập. Nó chống được một Redis chết, nhưng **không** chống được chuyện A đứng hình. Vẫn cần fencing token.

### Câu hỏi phỏng vấn hay gặp

- Khóa Redis hết hạn khi việc chưa xong thì sao?
- Fencing token là gì? Ai là người kiểm tra nó?
