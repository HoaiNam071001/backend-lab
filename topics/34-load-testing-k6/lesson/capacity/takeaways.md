### Cần nhớ

- Công suất không phải "bao nhiêu thì sập", mà là "bao nhiêu thì **vẫn giữ được cam kết**".
- Chạy đủ lâu, nhìn p99, chừa phần dư.
- Chạy 60 đến 70% là lành mạnh. 95% là đang chờ sự cố.

### Tìm chỗ nghẽn

Tăng tải tới khi p99 gãy, rồi xem thứ gì **đầy trước**:

| Thứ đầy | Dấu hiệu |
|---|---|
| CPU | 100%. Lấy profile (chủ đề 35) |
| Connection pool | CPU thấp, mọi người chờ mượn connection (chủ đề 1) |
| Khóa | CPU thấp, thêm máy không nhanh hơn (chủ đề 8) |
| Dịch vụ khác | Trace cho thấy thời gian nằm ở đó (chủ đề 43) |

Sửa xong thì **đo lại**: chỗ nghẽn sẽ chuyển sang nơi khác.

### Công thức đáng thuộc

Định luật Little: **số request đang xử lý = tốc độ tới × thời gian mỗi cái**. 100 request mỗi giây, mỗi cái 0,2 giây, thì lúc nào cũng có 20 cái đang chạy. Pool 10 connection là không đủ.

### Câu hỏi phỏng vấn hay gặp

- Vì sao độ trễ tăng vọt khi gần đầy tải?
- Bạn quyết định hệ thống cần mấy server thế nào?
