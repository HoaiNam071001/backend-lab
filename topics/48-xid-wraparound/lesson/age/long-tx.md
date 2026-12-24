Lần này sau mỗi đợt đều chạy `VACUUM (FREEZE)`. Nhưng có một phiên mở transaction, đọc một câu rồi để đó.

👉 Tuổi vẫn lên **50.000**. VACUUM chạy 5 lần, không báo lỗi lần nào, và không giúp được gì.

Phiên kia còn đang giữ ảnh chụp lúc nó bắt đầu. VACUUM không được đóng băng thứ gì mà phiên đó còn cần phân biệt.

Đây là lý do "đã bật autovacuum rồi" vẫn chưa đủ.
