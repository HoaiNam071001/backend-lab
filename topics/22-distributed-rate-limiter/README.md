<!-- status: todo -->
<!-- prepared: yes -->
# 22. Rate limiter phân tán

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: hard

## Mục tiêu

Token bucket và sliding window trên Redis, Lua script để atomic.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Đổi **Số server** ở bài `count` và đoán trước bản "tự đếm" lọt bao nhiêu
- [ ] Bài `window`: đổi cỡ xô từ `limit/5` thành `limit`. Giây đông nhất thành bao nhiêu?
- [ ] Viết thêm variant sliding window counter (đếm ô này cộng một phần ô trước)
- [ ] Có Docker thì `make up`, `make redis-cli`, rồi chạy thử đoạn Lua trong bài bằng `EVAL`
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
