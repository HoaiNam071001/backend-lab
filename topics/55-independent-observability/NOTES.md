# Ghi chú: Monitoring độc lập với hệ thống bị giám sát

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Giám sát dựa vào chính thứ nó giám sát thì mù đúng lúc cần. Và không có cảnh báo không có nghĩa là khỏe.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/55-independent-observability/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

Mô phỏng thời gian ảo.

**Registry chết 30 phút**, 20 dịch vụ.

| Cách | Số liệu lúc sự cố | Gọi người trực | Thấy nguyên nhân |
| --- | --- | --- | --- |
| Hỏi registry mỗi lần | 0% | không | không |
| Nhớ địa chỉ, kho dùng chung | 0% (600 số liệu không có chỗ ghi) | không | không |
| Nhớ địa chỉ, kho riêng | 100% | ngay | sau 2 phút |

**Ba kiểu hỏng**

| Luật | Bắt được | Chậm nhất |
| --- | --- | --- |
| Vượt ngưỡng lỗi | 1/3 | ngay |
| + mất số liệu | 2/3 | 2 phút |
| + nhịp tim ra ngoài | 3/3 | 2 phút (đặt 15 thì 14 phút) |

## Cách chọn và vì sao

- Giám sát nhớ danh sách cũ, kho số liệu và kênh cảnh báo nằm riêng.
- Cảnh báo cả khi mất số liệu.
- Nhịp tim gửi ra một dịch vụ bên ngoài.

## Đánh đổi và giới hạn

- Mô phỏng theo từng phút, không có mạng thật.
- Tách riêng tốn thêm tiền và công. Chỉ cần tách phần tối thiểu.

## Tài liệu nên đọc

- https://about.roblox.com/newsroom/2022/01/roblox-return-to-service-10-28-10-31-2021
- https://sre.google/sre-book/monitoring-distributed-systems/
- https://prometheus.io/docs/practices/alerting/

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
