### Cần nhớ

- Bản sao và backup giải quyết **hai vấn đề khác nhau**. Cần cả hai.
- Hai con số phải thống nhất với sếp **trước** sự cố:
  - **RPO**: chấp nhận mất tối đa bao nhiêu dữ liệu
  - **RTO**: chấp nhận ngừng tối đa bao lâu

### Khi vừa xóa nhầm

1. **Ghi lại giờ chính xác**. Đây là thông tin quý nhất.
2. Khôi phục ra một database **mới**, đừng đè lên cái cũ.
3. Chép riêng bảng bị mất về. Các bảng khác vẫn đang có dữ liệu mới.

### Dùng gì

Đừng tự viết. **pgBackRest** hoặc **wal-g** lo việc nén, mã hóa, đẩy lên S3, dọn bản cũ. Database thuê trên cloud thì thường đã có sẵn PITR, hãy xem nó **đang bật** không và giữ được mấy ngày.

### Quy tắc 3-2-1

3 bản, trên 2 loại lưu trữ, 1 bản ở **nơi khác**. Và phải có ít nhất một bản mà tài khoản production **không xóa được**.

### Câu hỏi phỏng vấn hay gặp

- Có replica rồi, vì sao còn cần backup?
- PITR hoạt động thế nào?
