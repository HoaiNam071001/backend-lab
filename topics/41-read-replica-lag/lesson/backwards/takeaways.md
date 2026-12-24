### Cần nhớ

- Lời hứa ở đây tên là **monotonic reads**: thời gian không chạy lùi.
- Gắn mỗi người với một bản sao, hoặc nhớ LSN lớn nhất người đó từng thấy.
- Load balancer nên tự loại bản sao trễ quá vài giây.

### Các mức nhất quán, bằng lời thường

| Tên | Nghĩa |
|---|---|
| Eventual | Rồi sẽ đúng, không biết khi nào |
| Monotonic reads | Không thấy thời gian chạy lùi |
| Read-your-writes | Thấy ngay thứ mình vừa ghi |
| Strong | Như thể chỉ có một bản duy nhất |

Phần lớn giao diện chỉ cần hai dòng giữa.

### Câu hỏi phỏng vấn hay gặp

- Monotonic reads là gì? Làm thế nào để có nó?
- Load balancer luân phiên giữa các replica gây ra vấn đề gì?
