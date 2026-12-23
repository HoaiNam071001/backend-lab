<!-- status: todo -->
<!-- prepared: yes -->
# 15. Rò rỉ goroutine

- Nhóm: Concurrency trong Go
- Mức độ: hard

## Mục tiêu

Tạo leak có chủ đích, phát hiện bằng pprof và goleak.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bật `net/http/pprof` trong một service Go của bạn và lấy goroutine profile
- [ ] Thêm `defer goleak.VerifyNone(t)` vào một test có sẵn trong dự án
- [ ] Viết một ví dụ rò vì quên `resp.Body.Close()` rồi bắt nó bằng goleak
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
