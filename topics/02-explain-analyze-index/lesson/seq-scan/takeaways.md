- Thấy `Seq Scan` đừng vội hoảng. Hỏi trước: query cần bao nhiêu phần trăm bảng? Bảng có lớn không? Bảng vài trăm dòng thì seq scan luôn nhanh nhất.
- Không có ngưỡng cố định. Thường dưới vài phần trăm thì index thắng, nhưng còn tùy các dòng nằm gần nhau hay rải rác.
- Planner chọn lạ thì kiểm tra theo thứ tự: `ANALYZE` lại, so ước lượng với thực tế, xem `random_page_cost` có hợp với ổ đĩa không.
- Tìm query đáng tối ưu bằng `pg_stat_statements`, xếp theo `total_exec_time`. Một query 5 ms chạy 1 triệu lần đáng sửa hơn query 2 giây chạy mỗi ngày một lần.

**Câu hỏi phỏng vấn:** *"Có index rồi mà Postgres không dùng. Kể các lý do có thể."*
