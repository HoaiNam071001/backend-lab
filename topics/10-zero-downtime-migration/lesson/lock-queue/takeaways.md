### Thêm cột: cái nào nhẹ, cái nào nặng (Postgres 11 trở lên)

| Lệnh | Mức độ |
|---|---|
| `ADD COLUMN phone text` | Tức thì |
| `ADD COLUMN x int DEFAULT 0` | Tức thì (trước bản 11 phải viết lại cả bảng) |
| `ADD COLUMN x uuid DEFAULT gen_random_uuid()` | **Viết lại cả bảng**, vì mỗi dòng một giá trị khác nhau |
| `SET NOT NULL` | Phải quét cả bảng trong lúc khóa (cách tránh ở bài 3) |

"Tức thì" vẫn cần khóa, nên vẫn cần `lock_timeout`.

### Cần nhớ

- Đặt `lock_timeout` cho **mọi** migration.
- Trước khi chạy, xem có transaction dài nào không (câu SQL ở chủ đề 07).
- Deploy theo hai bước: thêm cột trước, code dùng cột đó lên sau. Khi xóa cột thì ngược lại.

### Câu hỏi phỏng vấn hay gặp

- Thêm một cột có thể làm sập production như thế nào?
- `lock_timeout` khác `statement_timeout` ở đâu?
