# Ghi chú: N+1 query

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Query nằm trong vòng lặp: N dòng thì N+1 lượt đi về tới DB. Từng query đều nhanh nên log query chậm không thấy gì.
Sửa vội bằng cách JOIN nhiều bảng con lại sinh lỗi khác: tổng tiền bị nhân lên.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/03-n-plus-one/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác, số trang và số query thì giống. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

100 đơn, 5 sản phẩm mỗi đơn, độ trễ mạng giả lập 1 ms.

| Cách | Query | Lượt đi về | Thời gian |
|---|---|---|---|
| Vòng lặp | 101 | 101 | 155 ms |
| = ANY($1) | 2 | 2 | 3,2 ms |
| JOIN | 1 | 1 | 1,4 ms |
| pgx.Batch | 101 | 2 | 4 ms |

**JOIN hai bảng con** (5 sản phẩm giá 10, 3 lần trả 7, 100 đơn)

| Cách | Tiền hàng (đúng 5.000) | Đã trả (đúng 2.100) |
|---|---|---|
| JOIN cả hai rồi SUM | 15.000 | 10.500 |
| Cộng trước rồi JOIN | 5.000 | 2.100 |
| Hai query riêng | 5.000 | 2.100 |

## Cách chọn và vì sao

- Mặc định dùng `= ANY($1)`, mỗi bảng con một query.
- JOIN cho quan hệ một-một.
- Phát hiện bằng cách đếm query trong test, xem `TestQueryCountGrowsOnlyForLoop`.

## Đánh đổi và giới hạn

- Danh sách ID quá dài thì chia nhỏ.
- Độ trễ mạng ở đây là `time.Sleep` trong tracer, nên thời gian thật còn cộng thêm phần của DB.

## Tài liệu nên đọc

- https://pkg.go.dev/github.com/jackc/pgx/v5#QueryTracer
- https://github.com/graphql/dataloader

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
