# Ghi chú: sync.Pool, singleflight, errgroup

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Ba công cụ cho ba việc khác nhau: việc giống nhau chỉ làm một lần (`singleflight`), nhiều việc khác nhau và gom lỗi (`errgroup`), dùng lại bộ nhớ (`sync.Pool`). Mỗi cái có một cái bẫy riêng.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/17-sync-primitives/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**singleflight**: 100 request, DB 100 ms, người đầu bỏ đi sau 50 ms.

| Cách | Query xuống DB | Người bị lỗi oan |
| --- | --- | --- |
| Ai cần thì gọi | 100 | 0 |
| ctx của người đầu | 1 | 99 |
| ctx tách riêng | 1 | 0 |

**errgroup**: 5 dịch vụ × 300 ms, một cái lỗi sau 30 ms.

| Cách | Lỗi ra ngoài | Lời gọi thừa | Client chờ |
| --- | --- | --- | --- |
| WaitGroup | Không | 4 | 300 ms |
| errgroup | Có | 4 | 300 ms |
| errgroup.WithContext | Có | 0 | 30 ms |

**sync.Pool**: 20.000 request, buffer 64 KB.

| Cách | Cấp phát mỗi request | GC | Thời gian | Lẫn dữ liệu |
| --- | --- | --- | --- | --- |
| Xin mới | 64 KB | 485 lần | 299 ms | Không |
| Pool, quên Reset | gần 0 | 0 | khoảng 1 ms | Có |
| Pool, có Reset | gần 0 | 0 | khoảng 1 ms | Không |

## Cách chọn và vì sao

- `singleflight`: `DoChan` cùng `context.WithoutCancel` và timeout riêng.
- `errgroup`: luôn dùng `WithContext` và truyền `gctx`.
- `sync.Pool`: chỉ khi profile cho thấy cần, và `Reset` lúc lấy ra.

## Đánh đổi và giới hạn

- `singleflight` chỉ gộp trong một instance.
- Bài `pool` chỉ đo riêng việc xin buffer. Trong request thật, lợi ích nhỏ hơn nhiều.

## Tài liệu nên đọc

- https://pkg.go.dev/golang.org/x/sync/singleflight
- https://pkg.go.dev/golang.org/x/sync/errgroup
- https://pkg.go.dev/sync#Pool

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
