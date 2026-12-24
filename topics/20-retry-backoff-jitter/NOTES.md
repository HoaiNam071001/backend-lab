# Ghi chú: Retry, backoff, jitter

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Retry dồn dập làm server vừa sống lại chết chìm trong việc từ chối. Retry ở nhiều tầng thì nhân lên: 3 tầng × 3 lần là 27 lời gọi.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/20-retry-backoff-jitter/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**500 client cùng kết nối lại**, server 1.000/giây, hạn 3 giây.

| Cách | Bỏ cuộc | Tổng request | Đợt đông nhất (10 ms) |
| --- | --- | --- | --- |
| Gọi lại ngay | 480 | 910.514 và 965.021 (hai lần chạy) | 3.840 |
| Backoff | 378 | 3.170 | 480 |
| Backoff + full jitter | 0 | khoảng 2.500 | khoảng 150 |

**Ba tầng retry**: 1.000 lần bấm.

| Cách | DB hỏng hẳn | DB lỗi 5% | Người dùng thấy lỗi (khi 5%) |
| --- | --- | --- | --- |
| Tầng nào cũng retry | 27.000 | 1.056 | 0 |
| Một tầng | 3.000 | 1.056 | 0 |
| Một tầng + budget 10% | 1.109 | 1.056 | 0 |

## Cách chọn và vì sao

- Backoff và full jitter, có trần, có giới hạn tổng thời gian.
- Chỉ một tầng retry. Dịch vụ quan trọng thì thêm budget.
- Chỉ retry lỗi tạm thời và thao tác idempotent.

## Đánh đổi và giới hạn

- Server trong bài là mô hình: từ chối một request tính bằng 1/10 công phục vụ. Tỉ lệ thật tùy hệ thống.
- Bài `amplify` không chờ giữa các lần thử, chỉ đếm số lời gọi.

## Tài liệu nên đọc

- https://aws.amazon.com/blogs/architecture/exponential-backoff-and-jitter/
- https://sre.google/sre-book/addressing-cascading-failures/
- https://blog.cloudflare.com/deep-dive-into-cloudflares-sept-12-dashboard-and-api-outage/

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
