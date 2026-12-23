<!-- status: todo -->
<!-- prepared: yes -->
# 13. Lock bi quan vs lạc quan

- Nhóm: Concurrency trong Go
- Mức độ: medium

## Mục tiêu

FOR UPDATE và version column; benchmark theo mức tranh chấp thấp và cao.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Chạy `stock` với 1, 10, 100, 1.000 sản phẩm và ghi số lần làm lại của bản version
- [ ] Thêm giới hạn 5 lần làm lại cho bản version. Khi tranh cao thì bao nhiêu đơn thất bại?
- [ ] Tìm một API cập nhật trong dự án của bạn và xem nó có đang lưu đè cả form không
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
