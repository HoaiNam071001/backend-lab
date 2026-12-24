<!-- status: todo -->
<!-- prepared: yes -->
# 29. Kafka: thứ tự và partition

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: hard

## Mục tiêu

Đảm bảo thứ tự theo key, rebalance, consumer lag.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `order`: thêm variant chia việc cho 4 goroutine theo `hash(key)`. Còn sai thứ tự không?
- [ ] Bài `lag`: tính nhẩm số partition ít nhất để hết tồn, rồi sửa số 12 trong code để kiểm tra
- [ ] Có Docker thì `make up-kafka` rồi tạo topic 3 partition, chạy 4 consumer và xem cái nào ngồi không
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
