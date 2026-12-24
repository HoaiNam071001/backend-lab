# Ghi chú: GC và allocation

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Cấp phát nhiều làm GC chạy thường xuyên. Giữ nhiều object sống làm mỗi lần GC nặng hơn. Hai nguyên nhân khác nhau, hai cách sửa khác nhau.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/36-gc-allocation/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Nối chuỗi** (5.000 dòng, file 204 KB)

| Cách | Bộ nhớ đã xin | Số lần xin | GC | Thời gian |
| --- | --- | --- | --- | --- |
| += | 513,2 MB | 9.921 | 206 | 100 ms |
| Builder | 0,9 MB | 24 | 0 | 1 ms |
| Builder + Grow | 0,2 MB | 2 | 0 | dưới 1 ms |

10.000 dòng với `+=`: 2.030 MB (gấp đôi dòng, gấp 4 bộ nhớ).

**Escape** (1 triệu lần gọi, struct 32 byte)

| Cách | Object mỗi lần | ns mỗi lần |
| --- | --- | --- |
| Trả con trỏ | 1 | 30 |
| Qua any | 1 | 35 |
| Trả giá trị | 0 | 1,1 |

**Heap còn sống**

| Cách | Số mục | Object | RAM | Một lần GC |
| --- | --- | --- | --- | --- |
| Slice con trỏ | 1 triệu | 2 triệu | 46 MB | 11,8 ms |
| Slice phẳng | 1 triệu | gần 0 | 23 MB | 0,6 ms |
| Slice con trỏ | 3 triệu | 6 triệu | 137 MB | 25,3 ms |
| Slice phẳng | 3 triệu | gần 0 | 69 MB | 0,7 ms |

## Cách chọn và vì sao

- Trong vòng lặp: `strings.Builder`, `make` có sẵn sức chứa.
- Struct nhỏ thì trả về giá trị.
- Cache hàng triệu mục thì bỏ con trỏ.
- Container: đặt `GOMEMLIMIT`.

## Đánh đổi và giới hạn

- Bài `escape` dùng `go:noinline` để giữ ranh giới hàm. Hàm nhỏ thật thường được inline và có thể không cấp phát.
- Chưa đo trực tiếp p99 của request khi GC chạy, chỉ đo thời gian một vòng GC.
- Chỉ tối ưu khi profile chỉ vào đây.

## Tài liệu nên đọc

- https://go.dev/doc/gc-guide
- https://go.dev/blog/ismmkeynote
- https://pkg.go.dev/runtime/debug#SetMemoryLimit

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
