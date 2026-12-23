- Query luôn tìm một nhóm nhỏ cố định (đang chờ, chưa đọc, chưa xóa) thì dùng partial index.
- Index không miễn phí. Mỗi index làm mọi lần ghi chậm đi một chút.
- Tìm index không ai dùng để xóa: xem cột `idx_scan = 0` trong `pg_stat_user_indexes`. Nhớ kiểm tra cả trên replica trước khi xóa.
- Mẫu này dùng lại ở bài job queue (chủ đề 09).

**Câu hỏi phỏng vấn:** *"Bảng 100 triệu dòng, 0,1% chưa xử lý. Bạn đánh index thế nào cho worker?"*
