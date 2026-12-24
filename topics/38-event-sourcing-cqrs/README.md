<!-- status: todo -->
<!-- prepared: yes -->
# 38. Event sourcing và CQRS

- Nhóm: Thiết kế hệ thống
- Mức độ: hard

## Mục tiêu

Xây một aggregate nhỏ, projection, khi nào đáng dùng.

## Đã soạn sẵn

- [x] 3 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Thêm snapshot cho bài `append`: cứ 100 sự kiện lưu một lần. Đo thời gian đọc với 10.000 sự kiện
- [ ] Thêm một projection mới "tổng tiền nạp theo ngày" rồi dựng lại từ đầu
- [ ] Bài `projection`: cho hai người ghi cùng lúc, một người commit chậm. Projector có bỏ sót không?
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
