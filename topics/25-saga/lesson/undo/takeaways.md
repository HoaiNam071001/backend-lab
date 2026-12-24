### Cần nhớ

- Lệnh hoàn lại phải chịu được ba tình huống: tới **trùng**, tới **trước**, và tới khi **không có gì để hoàn**.
- Hết giờ chờ không có nghĩa là thất bại. Nó có nghĩa là **không biết**.
- Một khóa chính `order_id` cộng với `ON CONFLICT DO NOTHING` giải quyết cả hai chiều.

### Khi viết test

Với mỗi cặp lệnh làm và hoàn, hãy thử đủ: `làm, hoàn`, `làm, hoàn, hoàn`, `hoàn, làm`, `hoàn, làm, hoàn`. Bốn dòng test, bắt được gần hết lỗi loại này.

### Giữ dấu bao lâu?

Lâu hơn thời gian message có thể bị kẹt. Queue giữ message 7 ngày thì giữ dấu ít nhất 7 ngày. Với tiền thì giữ luôn, một dòng tốn vài chục byte.

### Câu hỏi phỏng vấn hay gặp

- Lệnh bù trừ tới trước lệnh gốc thì xử lý thế nào?
- Vì sao timeout không được coi là thất bại?
