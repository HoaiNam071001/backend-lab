<!-- status: todo -->
<!-- prepared: yes -->
# 46. Envelope encryption

- Nhóm: Bảo mật mức hệ thống
- Mức độ: hard

## Mục tiêu

Data key và master key, xoay khóa không cần mã hóa lại toàn bộ.

## Đã soạn sẵn

- [x] 3 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `rotate`: cho đọc tài liệu ngay giữa lúc đang xoay, khi một nửa phong bì còn dùng khóa cũ
- [ ] Bài `swap`: thêm cách phá "dán lại bản mã cũ của chính mình" và tìm cách chặn
- [ ] Thay `seal` bằng `cipher.NewGCMWithRandomNonce` và chạy lại test
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
