<!-- status: todo -->
<!-- prepared: yes -->
# 21. Timeout, circuit breaker, bulkhead

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: medium

## Mục tiêu

Dịch vụ phụ thuộc chậm làm sập dịch vụ chính như thế nào và cách cô lập.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Tìm mọi `http.Get` và `http.DefaultClient` trong dự án của bạn
- [ ] Bài `slow-dependency`: tính trước timeout tối đa để gợi ý chiếm không quá 25 chỗ, rồi thử
- [ ] Đổi breaker sang đếm theo tỉ lệ lỗi trong 1 giây gần nhất thay vì 5 lỗi liên tiếp
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
