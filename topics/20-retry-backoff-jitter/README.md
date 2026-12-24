<!-- status: todo -->
<!-- prepared: yes -->
# 20. Retry, backoff, jitter

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: medium

## Mục tiêu

Exponential backoff, jitter, retry storm; tái hiện và chặn bằng retry budget.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `storm`: thay full jitter bằng "nửa cố định, nửa ngẫu nhiên" (equal jitter) và so kết quả
- [ ] Bài `amplify`: vẽ chuỗi gọi trong hệ thống của bạn, tầng nào đang retry? Nhân ra bao nhiêu?
- [ ] Viết hàm `isRetryable(err)` cho một HTTP client, kèm test cho 400, 429, 503 và timeout
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
