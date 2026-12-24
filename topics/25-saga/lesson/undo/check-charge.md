Sửa bằng cách ghi lại trạng thái từng đơn. Chỉ hoàn khi đơn đang ở trạng thái "đã trừ":

```sql
UPDATE payments SET status = 'refunded'
WHERE order_id = $1 AND status = 'charged'
-- sửa được 1 dòng thì mới cộng tiền
```

👉 Hết hoàn thừa. Nhưng giờ **30 khách bị trừ oan**: nhóm "hoàn tới trước".

Lệnh hoàn tới, tìm không thấy lệnh trừ nào, thế là bỏ qua. Lát sau lệnh trừ tới, thấy chưa có gì, nên trừ như thường.

Đây là cái bẫy: sửa lỗi gửi trùng thì **tạo ra** lỗi sai thứ tự. Và lỗi mới khó tìm hơn, vì chỉ có khi mạng chậm.
