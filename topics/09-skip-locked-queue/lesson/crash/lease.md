```sql
UPDATE jobs SET status = 'running', locked_until = now() + interval '300 ms'
WHERE id = (
    SELECT id FROM jobs
    WHERE status = 'pending'
       OR (status = 'running' AND locked_until < now())   -- hết hạn: lấy lại
    ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED
) RETURNING id;
```

**Ý tưởng:** không cho mượn mãi, chỉ cho **thuê có thời hạn** (lease). Hết hạn mà chưa xong thì coi như người thuê đã biến mất, người khác được lấy.

Lần đo mẫu: 4 job được làm lại, xong sau 535 ms, chậm hơn vì phải đợi hết hạn 300 ms.

| Ưu | Nhược |
|---|---|
| Không giữ transaction, job dài bao lâu cũng được | Phải chọn thời hạn hợp lý |
| Chịu được cả mất mạng | Job **có thể chạy hai lần** |

**Chọn thời hạn:** quá ngắn thì job đang chạy tốt bị người khác lấy mất, quá dài thì chờ lâu mới được làm lại. Với job dài, worker nên gia hạn định kỳ: cứ 20 giây đẩy `locked_until` thêm 60 giây.

**Vì sao vẫn có thể chạy hai lần:** worker cũ có thể không chết mà chỉ **chậm**. Hết hạn, người khác nhận job, rồi worker cũ tỉnh lại làm nốt. Vì vậy job phải **idempotent**: chạy lại không gây hại (chủ đề 19, 53).
