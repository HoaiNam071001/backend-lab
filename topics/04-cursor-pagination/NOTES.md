# Ghi chú: Cursor vs offset pagination

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

`OFFSET n` đọc n dòng rồi bỏ, nên càng sâu càng chậm. Nó đếm theo vị trí nên bài mới chen vào là lặp.
Cursor thiếu cột duy nhất thì sót dòng trùng thời gian. Cursor viết bằng `OR` thì đúng kết quả nhưng chậm như `OFFSET`.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/04-cursor-pagination/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác, số trang và số query thì giống. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

Bảng 300.000 bài, lấy 20 bài.

| Vị trí | OFFSET | Cursor |
|---|---|---|
| 1% | 15 trang | 4 trang |
| 10% | 119 trang | 5 trang |
| 50% | 578 trang | 4 trang |
| 90% | 1.038 trang | 4 trang |

Cursor viết bằng `OR`, ở 90%: 1.038 trang.

**Bảng 10 triệu bài, ở 90%**: `OFFSET` 34.488 trang, 964 ms. Cursor 4 trang, 0,1 ms.

**Có bài mới giữa hai trang** (200 bài, 20 bài mỗi trang, 3 bài mới mỗi lượt)

| Cách | Lặp | Sót |
|---|---|---|
| OFFSET | 33 | 0 |
| Cursor chỉ có created_at | 0 | 14 |
| Cursor (created_at, id) | 0 | 0 |

## Cách chọn và vì sao

Dùng cursor `(created_at, id) < ($1, $2)` với index cùng thứ tự. `OFFSET` chỉ cho trang quản trị ít dữ liệu.

## Đánh đổi và giới hạn

- Cursor không nhảy thẳng tới trang bất kỳ được.
- Cột sắp xếp phải không đổi. Xếp theo `updated_at` thì vẫn có thể lặp hoặc sót.

## Tài liệu nên đọc

- https://use-the-index-luke.com/no-offset
- https://www.postgresql.org/docs/16/functions-comparisons.html#ROW-WISE-COMPARISON

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
