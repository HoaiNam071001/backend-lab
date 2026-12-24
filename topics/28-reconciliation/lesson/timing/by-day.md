"Vậy lấy trọn ngày hôm qua, xong xuôi hết rồi còn gì."

```sql
-- mình:     WHERE created_at::date = '2026-01-01'   (giờ Việt Nam)
-- bên kia:  file báo cáo ngày 2026-01-01            (giờ UTC)
```

👉 8.241 cảnh báo, **8.236 báo nhầm**.

7 tiếng đầu ngày của mình thì bên kia xếp vào hôm trước. 7 tiếng cuối trong file của họ thì mình xếp vào hôm sau. Cả hai khúc đều thành "sai lệch": 14 tiếng × 600 giao dịch là khoảng 8.400.

Ngay cả khi cùng múi giờ, giao dịch lúc 23:59 bên mình vẫn có thể là 00:01 bên kia.
