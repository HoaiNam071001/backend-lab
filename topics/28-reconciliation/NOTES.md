# Ghi chú: Đối soát dữ liệu

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

So tổng thì các lỗi bù nhau sẽ lọt. So không đúng lúc thì toàn báo nhầm, và cảnh báo toàn báo nhầm thì không ai đọc.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/28-reconciliation/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Tìm sai lệch**: 12 sai lệch cố ý bù nhau.

| Cách | Tìm được | Dòng kéo về (100.000) | Dòng kéo về (500.000) |
| --- | --- | --- | --- |
| So tổng | 0 / 12 | 2 | 2 |
| So từng dòng | 12 / 12 | 199.992 | 999.992 |
| So theo nhóm 1.000 | 12 / 12 | 8.194 | 8.994 |

Nhóm 100 kéo 2.794 dòng, nhóm 10.000 kéo 80.014 dòng.

**Báo nhầm** (mô phỏng 2 ngày, 600 giao dịch/giờ, 5 cái mất thật)

| Cách | Cảnh báo | Báo nhầm | Biết chậm đi |
| --- | --- | --- | --- |
| Tới giây này | 80 | 75 | 0 |
| Theo ngày của từng bên | 8.241 | 8.236 | 0 |
| Chỉ so cái đủ cũ | 5 | 0 | 30 phút |
| Kiểm tra lại | 5 | 0 | 30 phút |

## Cách chọn và vì sao

- So theo mã giao dịch, hai chiều, có phân loại.
- Bỏ qua phần chưa đủ cũ, hoặc kiểm tra lại trước khi báo.
- Hai database lớn của chính mình: so dấu vân tay theo nhóm.

## Đánh đổi và giới hạn

- Bản theo nhóm vẫn phải đọc cả bảng ở mỗi bên để tính dấu vân tay. Nó chỉ tiết kiệm phần truyền và so.
- Bài `timing` dùng thời gian ảo, không có Postgres.
- Chưa làm phần sửa sai lệch. Nên ghi bút toán điều chỉnh (chủ đề 37), không UPDATE thẳng.

## Tài liệu nên đọc

- https://github.blog/news-insights/company-news/oct21-post-incident-analysis/
- https://www.postgresql.org/docs/16/functions-comparison.html
- https://en.wikipedia.org/wiki/Merkle_tree

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
