```sql
ALTER TABLE accounts SET (autovacuum_enabled = off);
-- rồi UPDATE cả bảng 20 lần
```

Nhiều người từng tắt autovacuum vì thấy nó "làm chậm DB". Đây là điều xảy ra sau đó.

👉 Bấm **Chạy** rồi mở nhật ký. Lần đo mẫu: 1.384 KB lên **28.656 KB**, gấp 21 lần. Đọc hết bảng chậm hơn hơn 2 lần.

Dòng cuối của nhật ký là điều bất ngờ nhất: chạy `VACUUM` sau cùng mà file **vẫn 28.656 KB**. VACUUM chỉ đánh dấu chỗ trống để dùng lại, không trả đĩa cho hệ điều hành (trừ khi phần trống nằm ở cuối file).

Muốn file nhỏ lại thật:

| Lệnh | Cái giá |
|---|---|
| `VACUUM FULL` | Khóa hẳn bảng, không ai đọc hay ghi được trong lúc chạy |
| `pg_repack` (extension) | Gần như không khóa, nhưng cần đĩa trống bằng cỡ bảng |

Vì vậy phòng dễ hơn chữa rất nhiều.
