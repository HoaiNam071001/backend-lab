# Ghi chú: Saga

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Một việc đi qua nhiều dịch vụ thì không có ROLLBACK chung. Mỗi bước cần một bước hoàn lại, và kế hoạch hoàn lại phải sống sót khi server chết. Lệnh hoàn lại cũng có thể tới trùng hoặc tới trước lệnh gốc.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/25-saga/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Đặt hàng**: 200 đơn, 20 đơn không giao được, 8 lần server chết sau khi trừ tiền.

| Cách | Khách mất tiền | Hàng bị giữ oan | Đơn giao được |
| --- | --- | --- | --- |
| Chỉ báo lỗi | 24 | 24 | 176 |
| Hoàn lại trong code | 8 | 8 | 176 |
| Saga có nhật ký | 0 | 0 | 180 |

**Lệnh hoàn tiền**: 90 đơn đã hủy, chia đều ba kiểu tới.

| Cách | Bị trừ oan | Được hoàn thừa |
| --- | --- | --- |
| Nhận là cộng | 0 | 30 |
| Chỉ hoàn nếu đã trừ | 30 | 0 |
| Ghi dấu đã hủy | 0 | 0 |

## Cách chọn và vì sao

- Trạng thái saga nằm trong database, một người điều phối, mỗi bước gọi lại được.
- Lệnh hoàn tới trước thì ghi dấu đã hủy, không bỏ qua.
- Trước hết hãy hỏi: có để chung một database được không?

## Đánh đổi và giới hạn

- Ba dịch vụ trong bài là ba transaction riêng trên cùng một Postgres, không phải ba database thật.
- Chưa mô phỏng bước hoàn lại bị lỗi nhiều lần. Ngoài đời cần thử lại có giãn cách và báo người.
- Saga không che trạng thái dở dang: người khác thấy được đơn đang xử lý.

## Tài liệu nên đọc

- https://microservices.io/patterns/data/saga.html
- https://learn.microsoft.com/en-us/azure/architecture/patterns/saga
- https://www.cs.cornell.edu/andru/cs711/2002fa/reading/sagas.pdf

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
