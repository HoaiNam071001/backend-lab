# Ghi chú: Đọc EXPLAIN ANALYZE và index

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Có index chưa chắc đã nhanh. Sai thứ tự cột thì vẫn phải đi qua một phần lớn index, mà `EXPLAIN` không có `BUFFERS` thì trông giống hệt bản đúng.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/02-explain-analyze-index/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác, số trang và số query thì giống. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

Bảng 200.000 đơn, 100 đơn mỗi user.

**20 đơn mới nhất của một user**

| Index | Trang phải đọc | Thời gian |
|---|---|---|
| Không có | 3.637 | 9,4 ms |
| (created_at, user_id) | 189 | 0,6 ms |
| (user_id, created_at) | 23 | dưới 0,1 ms |
| (user_id, created_at) INCLUDE (total) | 4 | dưới 0,1 ms |

Với 1.000.000 dòng: sai thứ tự đọc 779 trang, đúng thứ tự vẫn 23 trang.

**Tìm 1% đơn pending**

| Index | Số dòng trong index | Kích thước |
|---|---|---|
| (status, created_at) | 200.000 | 6.184 KB |
| (created_at) WHERE status = 'pending' | khoảng 2.000 | 64 KB |

**Tính tổng 99% số đơn**

| Cách | Trang chạm tới | Thời gian |
|---|---|---|
| Ép dùng index | 198.761 | 104 ms |
| Seq scan | 3.637 | 25 ms |
| Covering + random_page_cost 1.1 | 762 | 29 ms |

Bảng nằm trọn trong bộ nhớ nên hai cách cuối nhanh ngang nhau.

## Cách chọn và vì sao

- Cột so sánh bằng đứng trước, cột sắp xếp hoặc khoảng đứng sau.
- Query luôn tìm một nhóm nhỏ cố định: partial index.
- Cần phần lớn bảng: để seq scan.

## Đánh đổi và giới hạn

- Mỗi index làm chậm mọi lần ghi.
- Với `random_page_cost` mặc định (4.0), planner không chọn covering index ở bài cuối. Đây là quan sát thật khi soạn bài, không phải lý thuyết.

## Tài liệu nên đọc

- https://use-the-index-luke.com
- https://www.postgresql.org/docs/16/using-explain.html
- https://www.postgresql.org/docs/16/indexes-partial.html

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
