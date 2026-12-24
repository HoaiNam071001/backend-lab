<!-- status: todo -->
<!-- prepared: yes -->
# 10. Migration không downtime

- Nhóm: Database sâu
- Mức độ: hard

## Mục tiêu

Thêm cột, đổi kiểu, CREATE INDEX CONCURRENTLY trên bảng lớn đang có tải.

## Đã soạn sẵn

- [x] 3 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `lock-queue`: thử `lock_timeout` 5, 50, 300 ms. Người dùng khựng bao lâu, migration thử mấy lần?
- [ ] Tạo index `UNIQUE CONCURRENTLY` trên cột có dữ liệu trùng, rồi tìm index `INVALID` và dọn nó
- [ ] Bài `change-type`: bỏ trigger trong `expandContract` rồi chạy lại. Mất bao nhiêu lần ghi?
- [ ] Đọc lại 5 migration gần nhất của dự án bạn: cái nào có thể làm đứng ứng dụng?
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
