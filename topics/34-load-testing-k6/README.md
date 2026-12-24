<!-- status: todo -->
<!-- prepared: yes -->
# 34. Load test với k6

- Nhóm: Cache và hiệu năng
- Mức độ: medium

## Mục tiêu

Đọc p95, p99, tìm điểm nghẽn, coordinated omission.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `omission`: tăng thời gian đứng hình lên. p99 của vòng kín có đổi không?
- [ ] Bài `capacity`: đổi số worker và kiểm tra con số "khoảng 70% trần" còn đúng không
- [ ] Khi có k6: chạy kịch bản trong bài với một API của bạn, một lần `constant-vus`, một lần `constant-arrival-rate`
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
