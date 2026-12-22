- Giữ khóa càng ngắn càng tốt. Trong khóa chỉ có thao tác bộ nhớ, không có I/O.
- `defer mu.Unlock()` ở đầu hàm tiện nhưng dễ làm khóa rộng ra cả hàm. Nếu hàm có I/O, tách phần cần khóa ra một hàm nhỏ riêng.
- Triệu chứng ở production: p99 tăng theo tải, trong khi CPU và DB đều rảnh. Dùng `pprof` với block profile hoặc mutex profile để tìm khóa bị chờ lâu (chủ đề 35).
- Lỗi tương tự trong database: giữ transaction mở trong lúc gọi API bên ngoài. Dòng bị khóa lâu, connection pool cạn (chủ đề 01).

**Câu hỏi phỏng vấn:** *"Service CPU 10%, DB rảnh, mà p99 vẫn tăng khi tải tăng. Bạn nghi gì và kiểm tra thế nào?"*
