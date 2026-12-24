<!-- status: todo -->
<!-- prepared: yes -->
# 42. Tiến hóa API

- Nhóm: Thiết kế hệ thống
- Mức độ: medium

## Mục tiêu

Versioning, tương thích ngược, pagination ổn định.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `response`: thêm trạng thái đơn hàng mới và một app cũ dùng `switch` không có `default`. Chuyện gì xảy ra?
- [ ] Viết test cho API của bạn: lưu lại câu trả lời mẫu của bản cũ, bản mới phải còn đủ các trường đó
- [ ] Tìm trong dự án một chỗ đọc JSON rồi ghi lại. Trường lạ có bị mất không?
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
