# Ghi chú: Multi-tenancy

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Chung bảng thì rẻ, nhưng một câu quên lọc là lộ dữ liệu mọi khách. RLS chặn được nếu ứng dụng không dùng superuser và không để sót tên khách trên connection. Index cũng phải bắt đầu bằng khách.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/39-multi-tenancy/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Quên WHERE**: 20 khách, mỗi khách 50 đơn.

| Cách | Dòng bị lộ |
| --- | --- |
| Nhớ viết WHERE | 950 |
| RLS + superuser | 950 |
| RLS + role thường | 0 |

**Dùng lại connection**: 300 request, 30 request quên khai báo.

| Cách | Đúng | Rỗng | Thấy đơn người khác |
| --- | --- | --- | --- |
| SET cả phiên | 270 | 0 | 30 |
| SET LOCAL | 270 | 30 | 0 |

**20 đơn mới nhất** (số trang phải đọc)

| Index | Khách lớn | Khách nhỏ (300.000 đơn) | Khách nhỏ (1 triệu đơn) |
| --- | --- | --- | --- |
| (created_at) | 4 | 4.000 | 18.802 |
| (tenant_id, created_at) | 4 | 5 | 5 |

## Cách chọn và vì sao

- Chung bảng + `tenant_id` + RLS cho phần lớn khách. Khách lớn đòi riêng thì tách database.
- Role của app không sở hữu bảng. Luôn `SET LOCAL` trong transaction.
- Mọi index và khóa duy nhất bắt đầu bằng `tenant_id`.

## Đánh đổi và giới hạn

- Bài tự tạo role `lab39_app` rồi xóa khi xong. Role thuộc về cả server, không thuộc schema.
- Tách theo schema và theo database chỉ so bằng bảng, không chạy thử.
- RLS không chống được SQL injection, vì `app.tenant` ai chạy được SQL cũng đổi được.

## Tài liệu nên đọc

- https://www.postgresql.org/docs/16/ddl-rowsecurity.html
- https://www.postgresql.org/docs/16/sql-set.html
- https://learn.microsoft.com/en-us/azure/architecture/guide/multitenant/overview

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
