### Chọn cách nào

| Tình huống | Dùng |
|---|---|
| Chỉ đếm, bật/tắt cờ | `atomic` |
| Nhiều biến phải khớp nhau, hoặc "kiểm tra rồi mới làm" | `sync.Mutex` |
| Ít tranh chấp, muốn tránh khóa | CAS |
| Trạng thái phức tạp, xử lý tuần tự, cần `select`/hủy | Channel, một goroutine sở hữu |

### Giới hạn cần nhớ

1. **Mọi cách ở đây chỉ đúng trong một process.** Chạy 3 instance service thì mỗi instance có mutex riêng, không chặn được nhau. Khi đó phải để database làm: `UPDATE ... SET c = c + 1`, khóa dòng, hoặc cột version (chủ đề 13, 27).
2. **`go test -race` không bắt được mọi race.** Nó chỉ bắt hai goroutine cùng chạm một biến mà không đồng bộ. Còn kiểu "khóa để đọc, mở khóa, khóa lại để ghi" thì không còn data race, nhưng vẫn mất cập nhật. Đó là race về **logic**.
3. Sự cố thật: AWS DynamoDB 2025 là race logic giữa hai tiến trình. Bản cũ ghi đè bản mới, làm sập DNS khoảng 15 giờ (xem tab Sự cố thật, chủ đề 53).

### Câu hỏi phỏng vấn hay gặp

- `c++` từ nhiều goroutine có an toàn không? Vì sao?
- Mutex và atomic khác nhau thế nào? Khi nào atomic không đủ?
- Service chạy 3 instance thì mutex trong code còn tác dụng không? Làm sao đếm đúng?
- Race detector bắt được gì và không bắt được gì?
