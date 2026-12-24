<!-- status: todo -->
<!-- prepared: yes -->
# 30. Exactly-once là gì

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: hard

## Mục tiêu

Vì sao thực tế là at-least-once cộng idempotency, thử transactional producer.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `crash`: cho consumer lưu vị trí sau mỗi 10 message thay vì mỗi message. Bản `at-least-once` làm trùng bao nhiêu?
- [ ] Bài `transaction`: đếm số bản ghi trong topic B khi đọc bằng `read_uncommitted`
- [ ] Vẽ sơ đồ một luồng trong dự án của bạn, đánh dấu chỗ nào ra khỏi Kafka
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
