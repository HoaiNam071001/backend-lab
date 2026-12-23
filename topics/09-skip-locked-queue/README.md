<!-- status: todo -->
<!-- prepared: yes -->
# 09. Job queue bằng SKIP LOCKED

- Nhóm: Database sâu
- Mức độ: hard

## Mục tiêu

Làm queue ngay trên Postgres với FOR UPDATE SKIP LOCKED và advisory lock.

## Đã soạn sẵn

- [x] 3 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `cron`: đặt đồng hồ lệch nhau bằng 0 rồi 100 ms. Giải thích vì sao advisory lock từ đúng thành sai
- [ ] Thêm cột `attempts` vào bài `crash`: job lỗi quá 3 lần thì chuyển sang `failed`
- [ ] Đọc tài liệu của River (thư viện queue trên Postgres) và tìm xem họ thu hồi job kẹt thế nào
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
