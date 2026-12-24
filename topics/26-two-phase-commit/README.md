<!-- status: todo -->
<!-- prepared: yes -->
# 26. Two-phase commit

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: hard

## Mục tiêu

Cài bản đơn giản, xem vì sao ít dùng và coordinator chết thì sao.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `in-doubt`: trong lúc người điều phối chết, mở `make psql` và đọc `pg_prepared_xacts` với `pg_locks` (đặt 5.000 ms cho kịp)
- [ ] Khởi động lại Postgres khi đang có transaction đã PREPARE. Nó còn đó không?
- [ ] Bài `atomic`: chuyển dòng ghi quyết định xuống sau COMMIT PREPARED đầu tiên. Khi nào thì sai?
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
