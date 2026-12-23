Không có index nào ngoài khóa chính `id`, Postgres chỉ còn cách đọc hết bảng:

```
Limit
  ->  Sort  (Sort Key: created_at DESC)
        ->  Seq Scan on orders
              Filter: (user_id = 42)
              Rows Removed by Filter: 199900
```

**Đọc ra điều gì:** xem 200.000 dòng, bỏ 199.900 dòng, giữ 100 dòng, sắp xếp rồi lấy 20.

👉 Bấm **Chạy** rồi mở nhật ký để xem kế hoạch thật. Lần đo mẫu: **3.637 trang**, tức khoảng 28 MB cho một lần mở trang.

Thời gian chỉ khoảng 9 ms nên dễ tưởng là ổn. Nhưng 9 ms đó là **CPU chạy hết một nhân**. 100 người mở trang cùng lúc là DB quá tải, và bảng lớn gấp 10 thì chậm gấp 10.
