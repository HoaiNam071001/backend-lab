<!-- status: todo -->
<!-- prepared: yes -->
# 24. Inbox và consumer idempotent

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: hard

## Mục tiêu

Xử lý message trùng với at-least-once delivery.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `duplicate`: bỏ transaction ở bản `inbox`, cho lỗi xảy ra giữa hai câu lệnh. Tiền sai theo hướng nào?
- [ ] Bài `poison`: phân loại lỗi vĩnh viễn để đưa vào DLQ ngay, không thử 5 lần. Nhanh hơn bao nhiêu?
- [ ] Viết câu dọn bảng `inbox`. Giữ bao nhiêu ngày thì an toàn?
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
