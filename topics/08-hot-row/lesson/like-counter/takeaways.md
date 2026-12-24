### Chọn cách nào

| Tình huống | Dùng |
|---|---|
| Tải vừa phải | Một dòng, nhưng giữ khóa thật ngắn (bài tiếp theo) |
| Cần đúng ngay lập tức | Chia nhiều ngăn |
| Trễ một chút không sao (like, lượt xem) | Gom rồi ghi định kỳ |
| Không cần số chính xác | Hiển thị số gần đúng, "1,2 triệu" |

### Nhận ra hot row

- Thêm server hay thêm connection mà không nhanh hơn, trong khi CPU của DB vẫn rảnh.
- `pg_stat_activity` có nhiều dòng `wait_event_type = 'Lock'` cùng một câu `UPDATE`.

Không riêng Postgres: cột đếm trong MySQL, partition nóng trong Kafka hay Cassandra (sự cố của Discord ở trang Sự cố thật) đều cùng bản chất và cùng lời giải là **chia nhỏ hoặc gom lại**.

### Câu hỏi phỏng vấn hay gặp

- Thiết kế bộ đếm lượt xem cho video có 1 triệu lượt xem mỗi phút.
- Flash sale 10.000 người tranh 100 món, dòng tồn kho là hot row, xử lý ra sao?
- Chia bộ đếm thành nhiều ngăn thì mất gì?
