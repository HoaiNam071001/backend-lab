<!-- status: todo -->
<!-- prepared: yes -->
# 04. Cursor vs offset pagination

- Nhóm: Database sâu
- Mức độ: medium

## Mục tiêu

Bảng 10 triệu dòng: so sánh hiệu năng và tính ổn định khi dữ liệu thay đổi giữa các trang.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Chạy `deep-page` ở vị trí 1%, 10%, 50%, 90% và ghi lại số trang của `OFFSET`
- [ ] Sửa `runShifting` để **xóa** bài giữa hai trang thay vì thêm. `OFFSET` sẽ lặp hay sót?
- [ ] Viết hàm mã hóa và giải mã cursor thành một chuỗi, kèm test với cursor bị sửa bậy
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
