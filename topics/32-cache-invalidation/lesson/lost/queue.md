Ghi "cần xóa key này" vào một bảng, **cùng transaction** với lần sửa giá. Một tiến trình đọc bảng đó và thử tới khi xóa được.

👉 Sai lâu nhất **1 giây**.

Đây là outbox (chủ đề 23). Cách khác cùng ý: đọc thẳng nhật ký của database bằng công cụ như Debezium, khi đó ngay cả sửa tay trong `psql` cũng được tính.
