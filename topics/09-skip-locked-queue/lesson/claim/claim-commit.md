```sql
UPDATE jobs SET status = 'running', locked_until = now() + interval '60 seconds'
WHERE id = (
    SELECT id FROM jobs WHERE status = 'pending'
    ORDER BY id LIMIT 1
    FOR UPDATE SKIP LOCKED
)
RETURNING id;
```

**Ý tưởng:** vẫn `SKIP LOCKED`, nhưng chỉ khóa trong lúc **nhận** job, khoảng 1 ms. Nhận xong là commit ngay, rồi chạy job mà không giữ transaction nào.

| Ưu | Nhược |
|---|---|
| Job chạy bao lâu cũng không giữ connection | Worker chết thì job kẹt ở `running`, phải có cơ chế thu hồi (bài sau) |
| Nhìn bảng là biết job nào đang chạy | Mỗi job tốn hai lần ghi |

Lần đo mẫu nhanh nhất: 126 ms.

**Đừng bỏ `FOR UPDATE SKIP LOCKED` trong câu con.** Thiếu nó, hai worker có thể cùng chọn một id.

**Đây là cách các thư viện như River dùng.**
