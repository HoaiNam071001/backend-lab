# Ghi chú: Load test với k6

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Load test dễ cho ra con số đẹp mà sai. Công cụ chờ server rồi mới gửi tiếp thì giấu mất lúc server chậm. Nhìn trung bình hoặc chạy quá ngắn thì cam kết quá tay.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/34-load-testing-k6/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Server đứng hình 2 giây**: 100 request mỗi giây, 20 giây.

| Cách đo | p99 | Request chậm | Đã gửi |
| --- | --- | --- | --- |
| Vòng kín | 1 ms | 1 | 1.801 |
| Vòng mở | 1.830 ms | 212 | 2.000 |

**Công suất**: 4 worker, trần 200 mỗi giây, cam kết p99 dưới 200 ms.

| Cách | Cam kết | p99 khi chạy 10 phút |
| --- | --- | --- |
| Nhìn trung bình | 192/giây | 413 ms |
| p99, chạy 2 giây | 180/giây | 220 ms |
| p99, chạy 2 phút, chừa 20% | 140/giây | 108 ms |

## Cách chọn và vì sao

- Đo web và API bằng vòng mở.
- Nhìn p99, chạy đủ lâu, cam kết 80% của mức đạt được.
- Tìm thứ đầy trước, sửa, rồi đo lại.

## Đánh đổi và giới hạn

- Bài này là mô phỏng viết bằng Go, chạy theo thời gian ảo và hạt giống cố định, nên lần nào cũng ra cùng con số. Chưa chạy k6 thật, kịch bản k6 trong bài chưa được chạy thử.
- Thời gian xử lý được bốc theo phân phối mũ. Hệ thống thật có thể đuôi dài hơn.

## Tài liệu nên đọc

- https://grafana.com/docs/k6/latest/using-k6/scenarios/concepts/open-vs-closed/
- https://sre.google/sre-book/service-level-objectives/
- https://brooker.co.za/blog/2021/08/05/utilization.html

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
