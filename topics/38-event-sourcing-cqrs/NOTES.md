# Ghi chú: Event sourcing và CQRS

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Lưu sự kiện thay vì trạng thái thì giải thích được mọi con số, đổi lại phải tự lo ba việc: ghi đè đồng thời, giữ bảng đọc khớp, và hiểu được sự kiện kiểu cũ.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/38-event-sourcing-cqrs/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Ghi sự kiện**: có 500, 10 người cùng rút 100.

| Cách | Rút được | Số dư | Thử lại |
| --- | --- | --- | --- |
| Kiểm tra rồi ghi thêm | 10 | −500 | 0 |
| Kèm phiên bản mong đợi | 5 | 0 | 35 |
| Kèm phiên bản, 40 người | 5 | 0 | 185 |

**Bảng đọc**: 300 sự kiện, 23 lần chết.

| Cách | Lệch | Tài khoản hiện sai |
| --- | --- | --- |
| Ghi sự kiện rồi cập nhật bảng | −230 | 10 / 10 |
| Cập nhật bảng rồi lưu vị trí | +230 | 10 / 10 |
| Cùng transaction | 0 | 0 / 10 |

**Sự kiện cũ**: 30 cũ, 70 mới. Đọc thẳng ra 3.501.500 đồng, có upcast ra đúng 5.000.000 đồng.

## Cách chọn và vì sao

- `UNIQUE (stream, version)` và thử lại khi trùng.
- Lưu vị trí đã đọc cùng transaction với bảng đọc.
- Ghi số phiên bản vào sự kiện từ ngày đầu, nâng cấp lúc đọc.
- Chỉ dùng cho phần cần giải thích lịch sử. Phần còn lại cứ là bảng thường.

## Đánh đổi và giới hạn

- Projector trong bài đọc từng sự kiện một cho dễ hiểu. Thật thì đọc theo lô.
- Bài chỉ có một người ghi nên không gặp lỗi `id` commit ngược thứ tự. Có nhắc trong phần kết luận.
- Chưa làm snapshot cho stream dài.

## Tài liệu nên đọc

- https://martinfowler.com/eaaDev/EventSourcing.html
- https://martinfowler.com/bliki/CQRS.html
- https://learn.microsoft.com/en-us/azure/architecture/patterns/event-sourcing

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
