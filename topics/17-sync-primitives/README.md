<!-- status: todo -->
<!-- prepared: yes -->
# 17. sync.Pool, singleflight, errgroup

- Nhóm: Concurrency trong Go
- Mức độ: hard

## Mục tiêu

Khi nào dùng cái nào, đo tác dụng thực tế.

## Đã soạn sẵn

- [x] 3 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Tìm trong dự án của bạn một `WaitGroup` có lời gọi có thể lỗi, và đổi sang `errgroup`
- [ ] Bài `errgroup`: dùng `gctx` cho một việc **sau** `g.Wait()`. Chuyện gì xảy ra?
- [ ] Viết benchmark cho một hàm thật có và không có `sync.Pool`, chạy với `-benchmem`
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
