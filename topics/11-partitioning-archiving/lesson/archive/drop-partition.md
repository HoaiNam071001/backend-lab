```sql
CREATE TABLE logs (...) PARTITION BY RANGE (created_at);
CREATE TABLE logs_2025_01 PARTITION OF logs
    FOR VALUES FROM ('2025-01-01') TO ('2025-02-01');

-- hết hạn
ALTER TABLE logs DETACH PARTITION logs_2025_01 CONCURRENTLY;   -- tách ra, không chặn ai
-- chép logs_2025_01 lên kho lưu trữ nếu cần, rồi:
DROP TABLE logs_2025_01;
```

👉 Với 3 triệu dòng: **33 ms**, 0,1 MB WAL, trả lại **47,5 MB** đĩa, VACUUM không có gì để dọn. Thời gian gần như không đổi dù tháng đó có bao nhiêu dòng.

| Ưu | Nhược |
|---|---|
| Xóa là xóa file, không động tới từng dòng | Phải tạo partition cho tháng sau **trước** khi sang tháng |
| Có bước ở giữa để lưu trữ | Khóa chính phải chứa cột thời gian |
| | Query không lọc theo thời gian thì chậm hơn (bài tiếp theo) |

**Sự cố kinh điển:** quên tạo partition tháng mới. Đúng 0 giờ ngày 1, mọi lệnh ghi báo `no partition of relation "logs" found for row`. Dùng `pg_partman` hoặc một cron tạo sẵn vài tháng, và cảnh báo khi còn dưới hai partition dự phòng.

`DETACH ... CONCURRENTLY` không chạy được trong transaction, giống `CREATE INDEX CONCURRENTLY`.
