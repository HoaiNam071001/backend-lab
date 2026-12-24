<!-- status: todo -->
<!-- prepared: yes -->
# 47. Audit log bất biến

- Nhóm: Bảo mật mức hệ thống
- Mức độ: medium

## Mục tiêu

Hash chain để phát hiện sửa, chỉ ghi thêm.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `tamper`: thêm cách phá thứ năm "đổi chỗ hai dòng". Từng kiểu nhật ký có bắt được không?
- [ ] Thêm `UNIQUE (prev)` vào bảng `chain` rồi chạy `read-last`. Kết quả khác gì?
- [ ] Tạo một role chỉ có quyền `INSERT` và thử `UPDATE` bảng audit bằng role đó
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
