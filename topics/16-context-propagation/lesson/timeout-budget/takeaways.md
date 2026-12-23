- Mỗi request có **một** deadline, đặt ở ngoài cùng, truyền xuống hết.
- Timeout tầng trong phải **ngắn hơn** tầng ngoài. Ngược lại thì tầng ngoài bỏ đi trước, tầng trong làm việc thừa.
- Đừng quên `http.Client` mặc định **không có timeout**. Luôn đặt `Timeout` hoặc dùng `NewRequestWithContext`.
- gRPC tự truyền deadline sang service bên kia. HTTP thì không, phải tự gửi kèm header nếu cần.
- Thử lại (retry) cũng phải nằm trong ngân sách này (chủ đề 20).

**Câu hỏi phỏng vấn:** *"Service A gọi B, B gọi C. Đặt timeout cho từng chặng thế nào? Vì sao?"*
