# Ghi chú: Memory model của Go

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Không đồng bộ thì goroutine khác có thể thấy các lần ghi sai thứ tự, hoặc thấy một struct nửa cũ nửa mới. Test thường vẫn xanh.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/18-go-memory-model/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Đảo thứ tự**: 1 triệu lượt.

| Cách | Lượt cả hai thấy 0 | Thời gian |
| --- | --- | --- |
| Biến thường | 17.260 đến 109.826, mỗi lần một khác | 37 ms |
| atomic | 0 | 39 ms |
| Mutex | 0 | 92 ms |

**Đọc rách**: 4 goroutine đọc, 300 ms.

| Cách | Đọc rách | Lần đọc |
| --- | --- | --- |
| Struct chung | 534.866 | 66 triệu |
| RWMutex | 0 | 2 triệu |
| atomic.Pointer | 0 | 43 triệu |

## Cách chọn và vì sao

- Mặc định dùng mutex, khóa cả lúc đọc.
- Đọc nhiều ghi hiếm: `atomic.Pointer`, thay cả bản.
- Luôn chạy `-race` trong CI.

## Đánh đổi và giới hạn

- Con số của bản lỗi phụ thuộc CPU, số nhân và lúc chạy. Trên máy khác có thể ra 0, và như vậy cũng không có nghĩa là đúng.
- Test của bản lỗi không chạy khi bật `-race`, vì race detector sẽ báo đỏ.

## Tài liệu nên đọc

- https://go.dev/ref/mem
- https://go.dev/doc/articles/race_detector
- https://pkg.go.dev/sync/atomic

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
