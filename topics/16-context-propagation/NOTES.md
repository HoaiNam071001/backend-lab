# Ghi chú: context xuyên các tầng

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Client đi rồi mà server vẫn làm, vì một tầng dùng `context.Background()` hoặc nhận `ctx` mà không kiểm tra. Timeout đặt riêng từng tầng thì cộng lại quá hạn. Ngược lại, việc nền dùng `r.Context()` thì bị hủy oan.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/16-context-propagation/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Client ngắt kết nối**: 50 request, 5 bước × 50 ms, client đi sau 75 ms (server HTTP thật).

| Cách | Bước thừa | Server còn bận |
|---|---|---|
| context.Background() | 150 | 196 ms |
| Nhận ctx, không kiểm tra | 150 | 191 ms |
| Truyền ctx xuống hết | 0 | 7 ms |

**Ngân sách 300 ms, dịch vụ giá treo**

| Cách | Trả lời sau | Dữ liệu thật |
|---|---|---|
| Timeout riêng từng lời gọi | 382 ms | 2/3 |
| Một deadline chung | 301 ms | 1/3 |
| Chia phần thời gian | 210 ms | 2/3 |

**Audit log sau khi trả lời**: 50 request.

| Cách | Log ghi được | Có trace ID |
|---|---|---|
| r.Context() | 0 | 0 |
| context.Background() | 50 | 0 |
| WithoutCancel + timeout | 50 | 50 |

## Cách chọn và vì sao

- Một deadline ở ngoài cùng, truyền `ctx` xuống tận I/O.
- Nhiều lời gọi nối tiếp thì chia phần thời gian và có dữ liệu dự phòng.
- Việc nền: `WithoutCancel` kèm timeout mới.

## Đánh đổi và giới hạn

- Hủy giữa chừng một chuỗi ghi cần transaction để không dở dang.
- Goroutine nền vẫn mất việc khi tiến trình bị tắt. Không được mất thì dùng bảng job hoặc outbox.
- Bài này giả lập I/O bằng timer, chưa kiểm tra việc hủy query thật trong Postgres.

## Tài liệu nên đọc

- https://go.dev/blog/context
- https://pkg.go.dev/context#WithoutCancel
- https://sre.google/sre-book/addressing-cascading-failures/

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
