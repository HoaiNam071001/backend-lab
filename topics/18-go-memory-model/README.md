<!-- status: todo -->
<!-- prepared: yes -->
# 18. Memory model của Go

- Nhóm: Concurrency trong Go
- Mức độ: hard

## Mục tiêu

Happens-before, vì sao đọc biến không đồng bộ là sai dù test không bắt được.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Chạy `RACE_DEMO=1 go test -race -run RaceDetector ./topics/18-go-memory-model/` và đọc báo cáo
- [ ] Đọc trang The Go Memory Model, phần Synchronization, rồi tự viết lại bảng happens-before
- [ ] Tìm trong dự án một biến dùng chung chỉ khóa lúc ghi mà không khóa lúc đọc
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
