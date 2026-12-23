<!-- status: todo -->
<!-- prepared: yes -->
# 06. Deadlock

- Nhóm: Database sâu
- Mức độ: hard

## Mục tiêu

Tự gây deadlock, đọc log Postgres, tránh bằng thứ tự lock nhất quán.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Chạy bản lỗi rồi đọc log server bằng `docker logs lab-postgres`. Tìm hai câu SQL gây deadlock
- [ ] Mở hai cửa sổ `make psql`, tự tạo bảng `accounts` hai dòng rồi gây deadlock bằng tay
- [ ] Tìm trong dự án của bạn một chỗ ghi nhiều dòng trong một transaction mà chưa sắp xếp
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
