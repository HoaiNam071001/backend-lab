### Ba trạng thái của breaker

| Trạng thái | Làm gì | Chuyển khi |
|---|---|---|
| Đóng | Cho qua, đếm lỗi | Lỗi vượt ngưỡng → mở |
| Mở | Từ chối ngay | Hết thời gian → nửa mở |
| Nửa mở | Cho vài request thăm dò | Tốt → đóng, lỗi → mở |

### Cần nhớ

- Tính lỗi theo **tỉ lệ** trong một khoảng thời gian (ví dụ 50% của ít nhất 20 request) thì chắc hơn đếm lỗi liên tiếp như trong bài.
- `400` và `404` **không** phải lỗi của dịch vụ, đừng tính vào breaker.
- Mỗi dịch vụ một breaker riêng. Dùng chung thì một cái hỏng ngắt hết.
- Breaker đổi trạng thái thì phải ghi log và cảnh báo.
- Trong Go, dùng thư viện có sẵn như `sony/gobreaker`. Bài này tự viết để hiểu.

### Câu hỏi phỏng vấn hay gặp

- Half-open để làm gì, bỏ đi thì sao?
- Dịch vụ khởi động lại liên tục dù code không lỗi, nghi điều gì?
