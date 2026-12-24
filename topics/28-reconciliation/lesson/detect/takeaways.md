### Cần nhớ

- Tổng khớp **không** có nghĩa là đúng.
- Phải so **hai chiều**. Chỉ duyệt sổ của mình thì không bao giờ thấy giao dịch mình bị thiếu.
- Phân loại, vì mỗi loại xử lý một kiểu.

| Loại | Thường do | Xử lý |
|---|---|---|
| Chỉ mình có | Gọi thanh toán lỗi mà vẫn ghi thành công | Hỏi lại API bên kia, rồi sửa trạng thái |
| Chỉ bên kia có | Mất webhook, server chết trước khi ghi | Ghi bổ sung, giao hàng cho khách |
| Lệch số tiền | Làm tròn, phí, hoàn một phần | Người xem, thường là lỗi trong code |

### Sửa thế nào cho an toàn

Đừng `UPDATE` thẳng. Ghi thêm một **bút toán điều chỉnh** có lý do (chủ đề 37), để sau này còn biết vì sao số thay đổi.

### Khi nào dùng cách nào

- Báo cáo của đối tác là file CSV: đằng nào cũng phải tải cả file, cứ so từng dòng.
- Hai database của chính mình (bản chính và bản sao, hoặc sau khi di chuyển dữ liệu): so theo nhóm. Cassandra dùng đúng ý này với cây nhiều tầng gọi là Merkle tree.

### Câu hỏi phỏng vấn hay gặp

- Tổng tiền hai bên bằng nhau, còn cần đối soát không?
- So hai bảng một tỷ dòng ở hai trung tâm dữ liệu thế nào?
