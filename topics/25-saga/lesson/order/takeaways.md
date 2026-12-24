### Cần nhớ

- Qua nhiều dịch vụ thì không có `ROLLBACK`. Chỉ có **làm thêm một việc nữa** để bù lại.
- Trạng thái của saga phải nằm trong **database**, không phải trong biến.
- Xếp bước **khó hoàn lại nhất xuống cuối**. Email đã gửi thì không thu về được, nên gửi sau cùng.

### Ai cầm nhịp?

| | Có người điều phối (orchestration) | Tự phản ứng với sự kiện (choreography) |
|---|---|---|
| Cách chạy | Một dịch vụ gọi lần lượt từng bên. Bài này làm vậy | Kho phát "đã giữ hàng", ví nghe thấy thì trừ tiền |
| Xem đơn đang ở đâu | Đọc một bảng | Phải ghép log của nhiều dịch vụ |
| Thêm bước mới | Sửa một chỗ | Thêm người nghe, không sửa ai |
| Hợp với | Từ 3 bước trở lên, có hoàn lại | 2 bước, ít khi lỗi |

Chưa chắc thì chọn **có người điều phối**. Tới lúc có sự cố lúc 2 giờ sáng, bạn sẽ muốn có một bảng để nhìn.

### Điều saga không cho bạn

Trong lúc saga đang chạy, người khác **thấy được trạng thái dở dang**: hàng đã giữ mà đơn chưa xong. Đây là khác biệt lớn với transaction. Nên có trạng thái rõ ràng như "đang xử lý" để hiển thị cho khách.

### Khi nào không cần saga

Nếu được, hãy để những thứ phải khớp nhau **chung một database**. Saga là giá phải trả cho việc tách dịch vụ. Cần saga ở khắp nơi thường là dấu hiệu tách sai chỗ.

Dự án thật có thể dùng Temporal hay AWS Step Functions: chúng giữ nhật ký và chạy tiếp giúp bạn.

### Câu hỏi phỏng vấn hay gặp

- Saga khác two-phase commit thế nào? (chủ đề 26)
- Bước hoàn lại bị lỗi thì làm gì?
- Vì sao mỗi bước trong saga phải idempotent?
