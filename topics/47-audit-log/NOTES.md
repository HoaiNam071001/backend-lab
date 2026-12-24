# Ghi chú: Audit log bất biến

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Nhật ký nằm trong database thì người quản trị sửa được. Hash nối chuỗi phát hiện được phần lớn, nhưng cần một mốc ở nơi khác mới bắt được người tính lại cả chuỗi. Nhiều người ghi cùng lúc thì chuỗi rẽ nhánh.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/47-audit-log/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Bốn cách phá**, 1.000 dòng.

| Cách phá | Bảng thường | Hash từng dòng | Nối chuỗi | Nối chuỗi + mốc |
| --- | --- | --- | --- | --- |
| Sửa một dòng | lọt | bắt được | bắt được | bắt được |
| Xóa ở giữa | lọt | lọt | bắt được | bắt được |
| Xóa phần cuối | lọt | lọt | lọt | bắt được |
| Tính lại mọi hash | lọt | lọt | lọt | bắt được |

**Ghi cùng lúc**: 16 request, 200 việc.

| Cách | Rẽ nhánh | Việc/giây (5 ms) | Việc/giây (20 ms) |
| --- | --- | --- | --- |
| Đọc dòng cuối rồi ghi | 154 | 1.972 | (không đo) |
| Khóa | 0 | 124 | 34 |
| Nối sau | 0 | 2.149 | 685 |

## Cách chọn và vì sao

- Hash nối chuỗi, gửi mốc định kỳ sang nơi khác quyền quản trị.
- Ghi ít thì khóa, ghi nhiều thì để một tiến trình nối sau.
- App chỉ có quyền `INSERT`.

## Đánh đổi và giới hạn

- Chỉ phát hiện, không khôi phục.
- Sửa trong khoảng giữa hai mốc thì vẫn lọt.
- "Mốc bên ngoài" trong bài là một biến trong RAM của chương trình Go.

## Tài liệu nên đọc

- https://www.postgresql.org/docs/16/explicit-locking.html#ADVISORY-LOCKS
- https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html
- https://research.swtch.com/tlog

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
