### Làm sao biết đang có key nóng?

Đồ thị trung bình không cho thấy. Cần đếm theo **từng key**: ghi lại 10 key được hỏi nhiều nhất mỗi phút. Nhiều hệ thống chỉ biết tổng số query tăng, không biết tăng vì ai.

### Gộp không giúp được khi

- Mỗi request hỏi một câu **khác nhau**, dù cùng chạm một chỗ. Bài 3.
- Là **ghi**. Ghi vào một chỗ nóng thì xem chủ đề 08.
- Có nhiều server, mỗi server chỉ gộp được phần của mình. Bài 2.

### Câu hỏi phỏng vấn hay gặp

- Bài đăng của người nổi tiếng làm sập database. Bạn làm gì, theo thứ tự nào?
- Cache 1 giây có ích gì?
