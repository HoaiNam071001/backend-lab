### Cần nhớ

- Lấy khóa: `SET key <ngẫu nhiên> NX PX <hạn>`, **một** lệnh. Đừng tách thành `SETNX` rồi `EXPIRE`.
- Mở khóa: Lua script so tên rồi mới xóa.
- Đừng tự viết. `redsync` cho Go đã làm sẵn hai điều trên.

### Gia hạn khóa

Việc lâu và không đoán trước được thì cho một goroutine gia hạn mỗi vài giây (watchdog). Gia hạn cũng phải so tên như lúc mở. Nhưng cả tiến trình đứng hình thì goroutine gia hạn cũng đứng hình theo.

### Câu hỏi phỏng vấn hay gặp

- Viết lệnh lấy và mở khóa trên Redis cho đúng.
- Vì sao giá trị của khóa phải là chuỗi ngẫu nhiên?
