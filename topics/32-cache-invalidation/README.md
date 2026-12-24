<!-- status: todo -->
<!-- prepared: yes -->
# 32. Cache invalidation

- Nhóm: Cache và hiệu năng
- Mức độ: hard

## Mục tiêu

Cache-aside, write-through, race giữa cập nhật DB và xóa cache.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `race`: sửa code cho 4 người sửa cùng lúc thay vì 2. Bản `delete-after` tệ thêm bao nhiêu?
- [ ] Bài `lost`: đổi hạn thành 10 phút, đoán trước bản `ttl` sai lâu nhất bao lâu
- [ ] Tìm trong dự án của bạn một chỗ xóa cache bên trong transaction
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
