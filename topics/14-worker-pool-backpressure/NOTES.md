# Ghi chú: Worker pool và backpressure

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Mỗi việc một goroutine thì dội sập dịch vụ phía sau. Có giới hạn số worker rồi, nhưng việc đến nhanh hơn xử lý thì hàng đợi dài mãi và mọi khách đều timeout.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/14-worker-pool-backpressure/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Giới hạn đồng thời**: 2.000 việc, dịch vụ chịu được 50.

| Cách | Lời gọi cùng lúc | Thời gian |
|---|---|---|
| Mỗi việc một goroutine | 1.737 đến 2.000 | khoảng 10 ms |
| Worker pool | 50 | 216 ms |
| Semaphore | 50 | 216 ms |
| errgroup.SetLimit | 50 | 215 ms |

**Quá tải**: đến 1.000/s, xử lý được 500/s, trong 1,5 giây, hạn 300 ms.

| Cách | Xong kịp hạn | Xong trễ | Từ chối | p99 |
|---|---|---|---|---|
| Hàng đợi không giới hạn | 278 | 1.220 | 0 | 1.548 ms |
| Đầy thì từ chối | 788 | 0 | 710 | 123 ms |
| Đầy thì bên gửi chờ | 791 | 0 | 0 | 132 ms |

Chạy gấp đôi thời gian, bản không giới hạn vẫn chỉ 276 request kịp hạn. Hàng đợi 300 thay vì 50 thì bản từ chối cũng trễ 766 request.

## Cách chọn và vì sao

- Làm N việc rồi chờ: `errgroup` với `SetLimit`.
- Luồng việc chạy mãi: worker pool.
- Nhận request từ ngoài: hàng đợi có giới hạn, đầy thì 503.
- Tự điều khiển được bên gửi: bắt chờ.

## Đánh đổi và giới hạn

- Giới hạn chỉ có tác dụng trong một instance.
- Dịch vụ giả lập ở đây không chậm đi khi quá tải, nên bản không giới hạn trông nhanh hơn thực tế.

## Tài liệu nên đọc

- https://pkg.go.dev/golang.org/x/sync/errgroup
- https://sre.google/sre-book/handling-overload/

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
