<!-- status: todo -->
<!-- prepared: yes -->
# 45. Thu hồi token ở quy mô lớn

- Nhóm: Bảo mật mức hệ thống
- Mức độ: hard

## Mục tiêu

Trade-off giữa stateless và revocation, denylist, token ngắn hạn.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `revoke`: đổi **Token ngắn hạn sống (phút)** và vẽ lại bảng "hở bao lâu / hỏi kho bao nhiêu"
- [ ] Bài `refresh`: cho phép dùng lại token cũ trong 10 giây để tránh báo động nhầm. Có mở đường cho kẻ trộm không?
- [ ] Thử sửa một byte trong token rồi chạy `TestTokenCannotBeForged`
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
