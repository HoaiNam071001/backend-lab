Trong transaction chỉ làm việc với Kafka. Muốn gửi email thì ghi "cần gửi email" ra topic B, để một consumer khác gửi, kèm **khóa chống trùng** là mã message.

👉 B trùng **0**, email trùng **0**.

Consumer gửi email cũng có thể chết và gửi lại. Khóa chống trùng để dịch vụ email tự bỏ lần thứ hai (chủ đề 19). Nhà cung cấp không hỗ trợ khóa này thì phải chấp nhận lâu lâu trùng một cái.
