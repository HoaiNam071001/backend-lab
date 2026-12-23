### Khi nào dùng Postgres làm queue

| Nên | Không nên |
|---|---|
| Đã có Postgres, dưới khoảng vài nghìn job mỗi giây | Hàng chục nghìn message mỗi giây trở lên |
| Cần tạo job **cùng transaction** với dữ liệu (ghi đơn và tạo job gửi mail, cùng được hoặc cùng mất) | Nhiều hệ thống khác nhau cùng đọc một luồng sự kiện |

Điểm mạnh nhất là dòng thứ hai bên trái: không cần outbox (chủ đề 23) vì job và dữ liệu nằm chung một DB.

### Cần nhớ

- Đánh **partial index** cho job đang chờ: `CREATE INDEX ON jobs (id) WHERE status = 'pending'` (chủ đề 02).
- Xóa hoặc chuyển job cũ đi nơi khác, nếu không bảng phình to.
- Thư viện Go có sẵn: River. Nên hiểu nguyên lý rồi dùng thư viện.

### Câu hỏi phỏng vấn hay gặp

- `SKIP LOCKED` khác `NOWAIT` thế nào? (`NOWAIT` báo lỗi ngay khi gặp khóa, `SKIP LOCKED` lấy dòng khác.)
- Vì sao `SKIP LOCKED` không nên dùng cho báo cáo hay tính tổng? (Vì nó cố ý bỏ sót dòng.)
