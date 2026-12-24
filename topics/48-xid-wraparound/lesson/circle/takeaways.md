### Cần nhớ

- XID là một vòng tròn 32 bit. Dùng được khoảng **2,1 tỷ** số trước khi dòng cũ nhất gặp nguy hiểm.
- Chỉ transaction **có ghi** mới tốn số. `SELECT` thì không.
- Freeze là việc của VACUUM. Đừng tắt autovacuum.

### Các con số của Postgres

| Tuổi của bảng | Chuyện gì xảy ra |
|---|---|
| 200 triệu | Autovacuum tự chạy để freeze, kể cả khi bạn đã tắt autovacuum cho bảng đó |
| 1,6 tỷ | VACUUM bỏ qua việc dọn index để chạy nhanh nhất có thể |
| khoảng 2,1 tỷ | Từ chối ghi |

Bình thường không ai đi quá dòng đầu tiên. Đi quá được là vì freeze **không kịp** hoặc **bị cản**. Bài sau nói về chuyện đó.

### Câu hỏi phỏng vấn hay gặp

- Transaction ID wraparound là gì? Postgres làm gì để không mất dữ liệu?
- VACUUM làm những việc gì ngoài dọn dòng chết?
