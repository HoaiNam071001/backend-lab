<!-- status: todo -->
<!-- prepared: yes -->
# 53. Tiến trình chậm ghi đè dữ liệu mới

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: hard

## Mục tiêu

Hai worker áp dụng kế hoạch, bản chậm ghi đè bản mới và job dọn dẹp xóa nhầm; sửa bằng generation number và compare-and-set.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Đọc bài phân tích sự cố ở trang Sự cố thật và ghép từng bước với hai bài học này
- [ ] Bài `cleanup`, bản `foreign-key`: sửa để xóa từng bản một, bản bị từ chối thì bỏ qua
- [ ] Chạy bản `lock-one-side` ở mức `REPEATABLE READ`. Kết quả khác thế nào, và vì sao?
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
