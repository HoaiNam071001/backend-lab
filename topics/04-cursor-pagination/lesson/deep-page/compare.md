Bấm **Chạy tất cả**: hai bản đầu cùng đọc 1.038 trang, bản đúng đọc 4 trang.

Đặt **Trang nằm ở vị trí** = 1 rồi chạy lại: `OFFSET` cũng "đạt". Với vài trang đầu, `OFFSET` hoàn toàn ổn. Vấn đề chỉ đến khi đi sâu.

Với bảng **10 triệu dòng**, ở vị trí 90%, lần đo mẫu: `OFFSET` đọc 34.488 trang, mất khoảng 1 giây. Cursor vẫn **4 trang**, 0,1 ms. Bạn tự thử được bằng cách đặt **Số dòng** = 10.000.000, mỗi cách mất khoảng một phút để tạo dữ liệu.
