<!-- status: todo -->
<!-- prepared: yes -->
# 36. GC và allocation

- Nhóm: Cache và hiệu năng
- Mức độ: hard

## Mục tiêu

Escape analysis, giảm cấp phát, đo ảnh hưởng đến độ trễ đuôi.

## Đã soạn sẵn

- [x] 3 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Chạy `go test -bench . -benchmem ./topics/36-gc-allocation/` và đọc cột `allocs/op`
- [ ] Chạy `go build -gcflags=-m ./topics/36-gc-allocation/` rồi tìm dòng "escapes to heap" của `newPointer`
- [ ] Bài `live-heap`: thêm một trường `*int` vào `userFlat` rồi chạy lại. Một con trỏ duy nhất đổi được gì?
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
