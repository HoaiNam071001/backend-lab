### Chọn cách nào

- Dưới vài chục máy: **rendezvous**. Đơn giản, khó sai.
- Rất nhiều máy, hoặc cần trọng số: **vòng** với 100 đến 200 điểm mỗi máy.
- Database: hay dùng cách thứ ba, **số ô cố định**. Chia sẵn 16.384 ô (Redis Cluster) và ghi bảng "ô nào ở máy nào". Dời dữ liệu là dời nguyên ô, kiểm soát được từng bước.

### Chưa giải quyết được

- Một key quá nóng thì đứng ở máy nào cũng nóng. Xem chủ đề 52.
- Dời dữ liệu trong lúc vẫn phục vụ là bài khó riêng: ghi hai nơi, chép dần, rồi chuyển. Giống chủ đề 10.

### Câu hỏi phỏng vấn hay gặp

- Vì sao không dùng `hash % n` cho cụm cache?
- Virtual node giải quyết hai vấn đề nào? (Chia không đều, và máy mới chỉ đỡ tải cho một máy.)
- Một máy chết thì tải của nó đi đâu, trong từng cách?
