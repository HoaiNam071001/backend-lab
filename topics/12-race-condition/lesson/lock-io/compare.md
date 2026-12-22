Thử thay đổi tham số rồi **Chạy tất cả** lại:

- Tăng **Số request** lên 500: bản khóa rộng chậm tăng theo đường thẳng (500 × 5 ms), bản khóa hẹp gần như không đổi.
- Giảm **Thời gian gọi service** xuống 1 ms: chênh lệch nhỏ đi nhưng vẫn còn.

Đây là lý do hay nghe câu: **"đừng bao giờ giữ khóa khi làm I/O"**.
