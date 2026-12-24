### Cần nhớ

- Transaction không tự chống được ghi đè. Mặc định của Postgres **cho phép** lỗi này.
- Thứ tự ưu tiên: viết gọn trong **một câu SQL**, rồi tới `FOR UPDATE`, rồi mới nâng isolation level.
- Dùng `REPEATABLE READ` trở lên mà **không có vòng lặp thử lại** thì chỉ là đổi sai thầm lặng thành lỗi 500.

### Ở database khác

`REPEATABLE READ` của MySQL **không** hủy B trong tình huống này. Cùng tên nhưng khác hành vi, nên đừng mang thói quen từ database này sang database kia mà không thử.

### Câu hỏi phỏng vấn hay gặp

- Lost update là gì? Kể ba cách sửa.
- Gặp lỗi `40001` thì phải làm lại từ đâu?
