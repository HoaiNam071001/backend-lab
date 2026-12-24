### Cần nhớ

- Theo dõi **tuổi**, đừng chỉ theo dõi "autovacuum có bật không".
- VACUUM chạy xong mà tuổi không giảm: tìm kẻ đang cản.

### Cảnh báo nên có

```sql
SELECT datname, age(datfrozenxid) AS tuoi,
       round(100.0 * age(datfrozenxid) / 2100000000, 1) AS phan_tram
FROM pg_database ORDER BY tuoi DESC;
```

Nên cảnh báo từ khoảng 500 triệu, gọi người dậy từ 1 tỷ. Mốc 200 triệu là bình thường: khi đó autovacuum mới bắt đầu làm việc.

### Tìm kẻ cản đường

Có bốn loại, kiểm tra theo thứ tự:

```sql
-- 1. Transaction bỏ quên
SELECT pid, state, age(backend_xmin), query FROM pg_stat_activity
WHERE backend_xmin IS NOT NULL ORDER BY 3 DESC;
-- 2. Transaction đã PREPARE rồi bỏ đó (chủ đề 26)
SELECT gid, age(transaction) FROM pg_prepared_xacts;
-- 3. Replication slot không ai đọc (chủ đề 8)
SELECT slot_name, age(xmin), age(catalog_xmin) FROM pg_replication_slots;
-- 4. Replica bật hot_standby_feedback
SELECT application_name, age(backend_xmin) FROM pg_stat_replication;
```

Phòng từ đầu: đặt `idle_in_transaction_session_timeout`, ví dụ 5 phút.

### Nếu đã bị từ chối ghi

Dọn kẻ cản đường trước, rồi chạy `VACUUM` thường (không `FULL`) trên bảng già nhất. `VACUUM FULL` cần thêm một số mới và khóa cả bảng, chỉ làm tình hình tệ hơn.

### Câu hỏi phỏng vấn hay gặp

- Autovacuum vẫn chạy mà `age(datfrozenxid)` cứ tăng. Những nguyên nhân nào?
- Bạn đặt cảnh báo cho wraparound thế nào?
