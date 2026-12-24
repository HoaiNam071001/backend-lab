Hai bên cách xa nhau mà dữ liệu thì gần như giống hệt. Kéo hết về chỉ để tìm 12 dòng thì phí.

Chia giao dịch thành nhóm 1.000, mỗi bên tự tính **dấu vân tay** cho từng nhóm:

```sql
SELECT id / 1000 AS nhom,
       sum(hashtextextended(id || ':' || amount, 0)::numeric) AS van_tay
FROM ours GROUP BY 1;
```

Dấu vân tay giống nhau thì bỏ qua cả nhóm. Khác thì mới mở nhóm đó ra so từng dòng.

👉 Vẫn đủ **12 trên 12**, chỉ kéo về **8.194 dòng**, ít hơn 24 lần. Có 101 nhóm, chỉ 4 nhóm phải mở.

Hãy thử **Số giao dịch** = 500.000: so từng dòng phải kéo 999.992, so theo nhóm chỉ **8.994**. Dữ liệu gấp 5 mà công việc gần như không đổi.

Cộng các hash thay vì cộng số tiền là điểm mấu chốt. Hai số tiền có thể bù nhau, còn hai hash bù nhau đúng khít thì gần như không thể.
