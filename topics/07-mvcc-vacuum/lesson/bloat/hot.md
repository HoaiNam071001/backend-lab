```sql
CREATE TABLE accounts (...) WITH (fillfactor = 50);   -- mỗi trang 8 KB chỉ ghi đầy một nửa
```

**Ý tưởng:** chừa sẵn chỗ trống trong từng trang. Bản mới nằm **cùng trang** với bản cũ, nên Postgres làm được hai việc rẻ:

1. Không phải sửa index, vì index vẫn trỏ tới trang đó. Đây gọi là **HOT update** (heap-only tuple).
2. Lần sau ghé trang này, nó tự dọn rác ngay trong trang, không cần chờ VACUUM.

👉 Lần đo mẫu: bảng to gấp đôi ngay từ đầu (2.760 KB) nhưng gần như **không lớn thêm**, dù không chạy VACUUM lần nào.

| Ưu | Nhược |
|---|---|
| UPDATE nhẹ hơn, index không phình | Tốn chỗ ngay từ đầu |
| Đỡ phụ thuộc VACUUM | Sửa **cột có index** thì mất tác dụng |

Thực tế thường đặt 80 đến 90, không cần thấp như 50. **Dùng khi:** bảng bị sửa rất nhiều ở cột không có index, ví dụ bộ đếm hay trạng thái online.
