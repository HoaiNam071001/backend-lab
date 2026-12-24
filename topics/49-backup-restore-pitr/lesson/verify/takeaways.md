### Cần nhớ

> Chưa khôi phục thử thì chưa có backup, chỉ có **hy vọng**.

- Tự động khôi phục mỗi đêm hoặc mỗi tuần, có cảnh báo khi trượt.
- Cảnh báo cả khi job **không chạy**. Im lặng không có nghĩa là ổn.
- Trong shell, đặt `set -o pipefail`. Không có nó, `pg_dump | gzip` lỗi mà vẫn báo thành công.

### Lợi thêm

Mỗi lần khôi phục thử, bạn biết luôn **mất bao lâu**. Đó chính là RTO thật, không phải con số trên giấy.

### Diễn tập với con người

Mỗi quý một lần, đưa hướng dẫn cho một người **chưa từng làm** và để họ khôi phục. Bước nào họ vấp là bước tài liệu còn thiếu.

### Câu hỏi phỏng vấn hay gặp

- Làm sao bạn biết backup của mình dùng được?
- Kể một sự cố mất dữ liệu nổi tiếng và bài học.
