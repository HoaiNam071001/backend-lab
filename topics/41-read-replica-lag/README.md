<!-- status: todo -->
<!-- prepared: yes -->
# 41. Read replica và replication lag

- Nhóm: Thiết kế hệ thống
- Mức độ: hard

## Mục tiêu

Tái hiện bug đọc dữ liệu cũ, read-your-writes.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `own-write`: thêm variant đọc bản chính 6 giây sau khi ghi. Hết sai chưa? Bản chính gánh thêm bao nhiêu?
- [ ] Bài `backwards`: chia ngẫu nhiên thay vì luân phiên. Bao nhiêu người vẫn thấy rồi mất?
- [ ] Liệt kê những màn hình trong dự án của bạn bắt buộc phải đọc bản chính
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
