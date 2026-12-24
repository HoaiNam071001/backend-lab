# Ghi chú: Tracing với OpenTelemetry

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Một request đi qua nhiều dịch vụ, mỗi nơi chỉ thấy phần của mình. Không chuyển mã trace thì không ghép lại được. Lưu hết thì đắt, còn lưu ngẫu nhiên thì mất đúng những request lỗi.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/43-tracing-otel/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Chuyển mã trace**: bốn dịch vụ, chống gian lận chậm 200 ms.

| Cách | Trace cho 1 request | Tìm ra thủ phạm |
| --- | --- | --- |
| Tự ghi riêng | 4 | không |
| Gửi kèm traceparent | 1 | chống gian lận, 200 ms |

**Lấy mẫu**: 200.000 request, 100 cái lỗi.

| Cách | Trace lỗi còn giữ | Phải lưu | Phải giữ tạm |
| --- | --- | --- | --- |
| Đầu vào, 1% | 2 / 100 | 0,95% | 0 |
| Chờ xong mới quyết định | 100 / 100 | 1,00% | 1,6 triệu span |

## Cách chọn và vì sao

- Dùng OpenTelemetry, đừng tự viết.
- Ít request thì giữ hết. Nhiều thì head sampling. Hay mất trace lỗi thì mới lên tail sampling.
- Đếm lỗi bằng metric, không bằng trace đã lấy mẫu.

## Đánh đổi và giới hạn

- Bài `propagate` chạy bốn server HTTP thật trên máy, thời gian có dao động vài mili giây. `tracer.go` là bản rút gọn để học, không dùng SDK của OpenTelemetry.
- Bài `sampling` là mô phỏng.
- Tail sampling cần vận hành collector và nhiều bộ nhớ.

## Tài liệu nên đọc

- https://www.w3.org/TR/trace-context/
- https://opentelemetry.io/docs/languages/go/getting-started/
- https://opentelemetry.io/docs/concepts/sampling/

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
