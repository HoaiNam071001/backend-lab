Mức cao nhất: Postgres đảm bảo kết quả giống như các transaction chạy **lần lượt từng cái**.

👉 Cũng 0 vòng sai, 20 lỗi `40001`, 20 lần thử lại. Với lỗi này nó không hơn gì `REPEATABLE READ`. Bài sau mới thấy khác biệt.
