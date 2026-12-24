# Ghi chú: Timeout, circuit breaker, bulkhead

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Dịch vụ phụ thuộc bị treo giữ hết chỗ của server, làm chết cả tính năng không liên quan. Khi nó sống lại thì tải dồn vào làm nó sập tiếp.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/21-timeout-circuit-breaker/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Gợi ý bị treo**: server 50 chỗ, 300 request gợi ý/s, 100 thanh toán/s.

| Cách | Thanh toán thành công | p99 | Gợi ý chiếm tối đa |
| --- | --- | --- | --- |
| Không timeout | 8% | 21 ms | 50 |
| Timeout 300 ms | 61% | 321 ms | 50 |
| Timeout 50 ms | 100% | 21 ms | 16 |
| Timeout + bulkhead | 100% | 21 ms | 11 |
| Timeout + breaker | 100% | 150 ms | 50 (lúc đầu) |

**Lúc hồi phục**: chết 0,5 giây, lúc lạnh chịu 3 request cùng lúc.

| Cách | Sập lại | Lời gọi | 1/5 cuối thành công |
| --- | --- | --- | --- |
| Không breaker | 9 | 1.199 | 0% |
| Không half-open | 6 | 88 | 0% |
| Có half-open | 0 | 884 | 100% |

## Cách chọn và vì sao

- Timeout là bắt buộc, chọn theo số request/giây × thời gian chờ.
- Dịch vụ phụ không quan trọng: thêm bulkhead.
- Dịch vụ hay chết hẳn: thêm breaker có half-open.

## Đánh đổi và giới hạn

- Breaker cần thời gian để nhận ra lỗi, bulkhead có tác dụng ngay.
- Dịch vụ "lạnh" trong bài là giả lập, ngưỡng thật khác nhau từng hệ thống.
- Breaker tự viết ở đây để hiểu. Dự án thật nên dùng thư viện.

## Tài liệu nên đọc

- https://martinfowler.com/bliki/CircuitBreaker.html
- https://learn.microsoft.com/en-us/azure/architecture/patterns/bulkhead
- https://github.com/sony/gobreaker

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
