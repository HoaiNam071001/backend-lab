"Vậy báo trước, rồi mới COMMIT."

👉 Hết mất, nhưng bên giao hàng nhận **14 đơn không tồn tại**.

COMMIT vẫn có thể thất bại: vi phạm ràng buộc, mất kết nối, bị hủy vì deadlock. Database rollback được, còn message đã gửi thì không thu về được.
