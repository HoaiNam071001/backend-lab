```sql
CREATE INDEX ON orders (status) INCLUDE (total);
SET random_page_cost = 1.1;
```

**Ý tưởng:** query chỉ cần `status` và `total`. Để cả hai trong index thì đọc index thay cho bảng, mà index nhỏ hơn bảng nhiều. Lần đo mẫu: **762 trang** thay vì 3.637.

**Vì sao cần dòng thứ hai:** `random_page_cost` là giá planner gán cho một lần đọc nhảy cóc. Mặc định **4.0**, tính cho đĩa quay ngày xưa. Khi viết bài này, chỉ tạo index thôi thì planner vẫn chọn seq scan. Với SSD, giá trị hay dùng là **1.1**, và lúc đó planner mới thấy index rẻ hơn.

Để ý cột thời gian: hai cách **gần như bằng nhau** (29 ms và 25 ms), vì cả bảng đã nằm trong bộ nhớ. Lợi ích chỉ rõ khi bảng lớn hơn bộ nhớ, lúc đó mỗi trang bớt đọc là một lần bớt chờ đĩa.

**Dùng khi:** báo cáo chạy thường xuyên trên bảng rất rộng. Query chạy mỗi ngày một lần thì cứ để seq scan.
