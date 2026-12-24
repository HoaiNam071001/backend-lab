### Quy tắc

> Đừng tin kết quả kiểm tra của quá khứ. Điều kiện phải được xét **ở nơi ghi, ngay lúc ghi**.

### Generation number có ở khắp nơi

| Hệ thống | Tên gọi |
|---|---|
| Raft, etcd | term, revision |
| Kafka | leader epoch, producer epoch |
| Khóa phân tán (chủ đề 27) | fencing token |
| Kubernetes | resourceVersion |
| HTTP | ETag cùng If-Match |
| S3 | ghi có điều kiện (`If-Match`) |

### Cần nhớ

- Số phải do **một** nơi cấp và luôn tăng (sequence trong DB). Đừng dùng đồng hồ: hai máy lệch giờ nhau.
- Nơi lưu dữ liệu phải **kiểm tra** con số. Chỉ ghi nó vào log thì không bảo vệ được gì.
- Chủ động quay về bản cũ (rollback) thì tạo kế hoạch **mới** có nội dung cũ: bản 6 = nội dung bản 3.

### Câu hỏi phỏng vấn hay gặp

- Tiến trình giữ khóa bị khựng 30 giây rồi chạy tiếp, chuyện gì xảy ra?
- Fencing token là gì?
