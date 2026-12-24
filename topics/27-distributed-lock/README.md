<!-- status: todo -->
<!-- prepared: yes -->
# 27. Distributed lock

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: hard

## Mục tiêu

Redis lock, lock hết hạn khi tiến trình đang chạy, fencing token.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `expire`: sửa hạn khóa trong code cho dài hơn thời gian đứng hình (30 giây). Bản `ttl` còn sai không? Đổi lại mất gì?
- [ ] Viết bản khóa bằng `pg_advisory_xact_lock` và giải thích vì sao nó không cần fencing token
- [ ] Thêm goroutine gia hạn khóa. Trường hợp nào nó vẫn không cứu được?
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
