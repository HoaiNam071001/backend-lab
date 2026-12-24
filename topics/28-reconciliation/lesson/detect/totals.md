```sql
SELECT count(*), sum(amount) FROM ours;     -- 99.996 giao dịch, 3.449.960.000
SELECT count(*), sum(amount) FROM theirs;   -- 99.996 giao dịch, 3.449.960.000
```

👉 Khớp tới từng đồng. Tìm được **0 trên 12** sai lệch.

Tổng khớp chỉ nói rằng các lỗi **cộng lại bằng 0**. Ở đây chúng được cố tình xếp cho bù nhau. Ngoài đời không hiếm: một job ghi nhầm mã đơn sẽ tạo ra đúng một dòng thừa và một dòng thiếu với cùng số tiền.

So tổng vẫn đáng làm vì gần như miễn phí. Tổng **lệch** thì chắc chắn có lỗi. Tổng khớp thì chưa nói lên gì.
