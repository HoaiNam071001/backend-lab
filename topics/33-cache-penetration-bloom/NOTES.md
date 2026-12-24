# Ghi chú: Cache penetration và bloom filter

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Thứ không tồn tại thì không cache được, nên bot quét mã ngẫu nhiên sẽ xuyên qua cache xuống thẳng database.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/33-cache-penetration-bloom/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Mã không tồn tại**: 50.000 request, 100.000 sản phẩm thật.

| Cách | Query xuống database | Rác trong cache |
| --- | --- | --- |
| Không làm gì | 50.000 | 0 |
| Cache câu "không có" | 50.000 | 50.000 |
| Bloom filter | 397 | 0 |

Với 1 triệu sản phẩm: 409 câu.

**Chỉnh bloom filter**

| Cách | Mã giả lọt qua | Sản phẩm thật bị 404 | Bộ nhớ |
| --- | --- | --- | --- |
| 2 bit | 39,6% | 0 | 24 KB |
| 10 bit, quên cập nhật | 0,83% | 992 / 1.000 | 122 KB |
| 10 bit, thêm ngay | 0,87% | 0 | 122 KB |
| 15 bit | 0,1% | 0 | 183 KB |

## Cách chọn và vì sao

- Trước hết kiểm tra định dạng mã và giới hạn số lần 404.
- Nhiều người hỏi cùng một mã không có: cache câu "không có".
- Mã ngẫu nhiên, lượng lớn: bloom filter 10 bit mỗi phần tử.

## Đánh đổi và giới hạn

- Bloom filter trong bài là code thật. Cache và database là bản giả chỉ đếm số lần gọi.
- Không xóa được phần tử, phải dựng lại định kỳ.
- Quên thêm phần tử mới là gây 404 cho dữ liệu thật.

## Tài liệu nên đọc

- https://en.wikipedia.org/wiki/Bloom_filter
- https://redis.io/docs/latest/develop/data-types/probabilistic/bloom-filter/
- https://samwho.dev/bloom-filters/

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
