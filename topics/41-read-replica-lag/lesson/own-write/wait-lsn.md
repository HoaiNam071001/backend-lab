Thôi đoán, **hỏi thẳng**. Postgres đánh số mọi thay đổi, gọi là **LSN**. Ghi xong thì lấy số đó, giữ trong cookie hoặc session:

```sql
-- trên bản chính, ngay sau COMMIT
SELECT pg_current_wal_lsn();                      -- 0/3000060

-- trên bản sao, trước khi đọc
SELECT pg_last_wal_replay_lsn() >= '0/3000060';   -- đã tới chưa?
```

Tới rồi thì đọc bản sao. Chưa tới thì đọc bản chính.

👉 **0 lần** thấy dữ liệu cũ, và chỉ **1%** lượt đọc phải nhờ bản chính. Vừa đúng hơn vừa nhẹ hơn cách trên.
