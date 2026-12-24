Giữ JWT, thêm một danh sách những token **đã hủy**. Mỗi request xem token có nằm trong đó không.

👉 Cũng chặn **ngay**, cũng hỏi **100 lần**. Nhưng danh sách chỉ có **1 mục**, thay vì 500.

Mỗi mục chỉ cần sống tới lúc token hết hạn. Vì danh sách rất nhỏ, có thể chép sẵn vào RAM của từng server và cập nhật vài giây một lần, khi đó khỏi cần hỏi mạng.
