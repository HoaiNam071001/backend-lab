### Khuôn chung cho mọi thay đổi lớn

1. **Mở rộng:** thêm cái mới, chưa ai dùng.
2. **Ghi cả hai:** bằng trigger, hoặc trong code ứng dụng.
3. **Chép dữ liệu cũ** từng đợt nhỏ. Lưu lại đã chép tới đâu để chạy tiếp được.
4. **Đọc từ cái mới**, so sánh, theo dõi vài ngày.
5. **Thu gọn:** bỏ cái cũ.

Khuôn này dùng được cả khi tách bảng, đổi tên cột, hay chuyển sang database khác.

### `SET NOT NULL` mà không quét bảng trong lúc khóa

```sql
ALTER TABLE t ADD CONSTRAINT c CHECK (x IS NOT NULL) NOT VALID;  -- tức thì
ALTER TABLE t VALIDATE CONSTRAINT c;                             -- quét, nhưng vẫn đọc ghi được
ALTER TABLE t ALTER COLUMN x SET NOT NULL;                       -- dùng lại kết quả trên, tức thì
```

### Cần nhớ

- Giữa các đợt chép nên nghỉ một chút, để replica theo kịp và autovacuum kịp dọn.
- Khóa chính mới tạo thì dùng `bigint` ngay từ đầu.

### Câu hỏi phỏng vấn hay gặp

- Đổi kiểu cột trên bảng 1 tỷ dòng mà không dừng dịch vụ, làm từng bước ra sao?
- Vì sao phải có trigger **trước** khi chép dữ liệu cũ?
