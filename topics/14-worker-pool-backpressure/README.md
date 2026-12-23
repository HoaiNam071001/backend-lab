<!-- status: todo -->
<!-- prepared: yes -->
# 14. Worker pool và backpressure

- Nhóm: Concurrency trong Go
- Mức độ: medium

## Mục tiêu

Bounded concurrency, hàng đợi có giới hạn, từ chối khi quá tải.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `overload`: tính trước cỡ hàng đợi tối đa để mọi request xong trong 300 ms, rồi thử
- [ ] Viết một HTTP handler trả 503 kèm `Retry-After` khi hàng đợi đầy
- [ ] Viết bản kết hợp: chờ tối đa 50 ms, vẫn đầy thì từ chối
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
