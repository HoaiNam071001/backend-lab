### Kiểm tra bảng của bạn

```sql
SELECT relname, n_live_tup, n_dead_tup, last_autovacuum
FROM pg_stat_user_tables ORDER BY n_dead_tup DESC LIMIT 10;
```

`n_dead_tup` lớn mà `last_autovacuum` rất lâu rồi, hoặc trống, là có vấn đề.

### Cần nhớ

- `UPDATE` là ghi bản mới cộng để lại rác. `DELETE` cũng chỉ để lại rác.
- VACUUM làm chỗ trống **dùng lại được**, không làm file nhỏ đi.
- Đừng tắt autovacuum. Bảng nóng thì chỉnh cho nó chạy thường xuyên hơn.
- Autovacuum còn một việc sống còn khác: giữ cho số transaction không bị quay vòng (chủ đề 48).

### Câu hỏi phỏng vấn hay gặp

- MVCC là gì? Vì sao người đọc không chặn người ghi?
- Xóa một nửa bảng rồi mà đĩa không giảm, vì sao?
- VACUUM khác VACUUM FULL thế nào?
