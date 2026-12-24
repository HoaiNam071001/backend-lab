<!-- status: todo -->
<!-- prepared: yes -->
# 23. Outbox pattern

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: hard

## Mục tiêu

Ghi DB và phát sự kiện không mất, không trùng; relay đọc outbox.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `relay`: chạy hai relay cùng lúc với `SKIP LOCKED`. Có đơn nào bị gửi hai lần không?
- [ ] Tạo index một phần trên `sent_at IS NULL`, thêm 1 triệu dòng đã gửi, so `EXPLAIN` trước và sau
- [ ] Thêm `LISTEN/NOTIFY` để relay dậy ngay khi có đơn mới (xem chủ đề 14)
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
