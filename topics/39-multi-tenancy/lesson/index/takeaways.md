### Cần nhớ

- Chung bảng thì gần như **mọi index đều bắt đầu bằng `tenant_id`**. Khóa duy nhất cũng vậy: `UNIQUE (tenant_id, email)`.
- Dùng RLS cũng thế: luật RLS chính là một điều kiện `tenant_id = ...`, vẫn cần index như thường.
- Đo thời gian phản hồi **theo từng khách**, đừng chỉ nhìn trung bình.

### Khách ồn ào

Index chỉ giải quyết phần đọc. Một khách chạy báo cáo nặng vẫn chiếm CPU của mọi người. Các cách hay dùng, từ nhẹ tới nặng:

- Giới hạn số request theo khách (chủ đề 34)
- `statement_timeout` cho mỗi query
- Queue chia lượt theo khách, để một khách đẩy 100.000 job không chặn hết
- Chuyển khách lớn nhất sang database riêng

### Câu hỏi phỏng vấn hay gặp

- Vì sao khách ít dữ liệu lại có thể chậm hơn khách nhiều dữ liệu?
- Một khách chiếm 80% tải. Bạn làm gì?
