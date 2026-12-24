<!-- status: todo -->
<!-- prepared: yes -->
# 44. Chữ ký request và chống replay

- Nhóm: Bảo mật mức hệ thống
- Mức độ: medium

## Mục tiêu

HMAC, nonce, timestamp, cửa sổ thời gian.

## Đã soạn sẵn

- [x] 3 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Viết middleware `net/http` kiểm tra chữ ký, timestamp và nonce, kèm test
- [ ] Thay `nonceStore` bằng Redis `SET NX EX` (cần `make up`)
- [ ] Đọc cách Stripe ký webhook và so với bài: họ ký những gì?
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
