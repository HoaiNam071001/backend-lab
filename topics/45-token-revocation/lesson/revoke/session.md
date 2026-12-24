Bỏ JWT, dùng **phiên** (session) cổ điển: cookie chỉ là một mã ngẫu nhiên, mọi thông tin nằm trong Redis. Hủy là xóa một dòng.

👉 Bị chặn **ngay lập tức**. Cứ 100 request thì hỏi kho **100 lần**.

Nghe có vẻ tốn, nhưng một lần đọc Redis khoảng nửa mili giây. Với phần lớn trang web, đây là lựa chọn **đúng và đơn giản nhất**.
