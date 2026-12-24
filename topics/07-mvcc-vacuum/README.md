<!-- status: todo -->
<!-- prepared: yes -->
# 07. MVCC và vacuum

- Nhóm: Database sâu
- Mức độ: hard

## Mục tiêu

Dead tuple, bloat, long transaction gây hại gì, autovacuum hoạt động ra sao.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Chạy câu `pg_stat_user_tables` ở bước Kết luận trên một database của bạn. Bảng nào nhiều dead tuple nhất?
- [ ] Mở hai cửa sổ `make psql`: một bên `BEGIN; SELECT 1;` rồi để đó, bên kia `UPDATE` và `VACUUM VERBOSE`. Tìm dòng "dead but not yet removable"
- [ ] Đặt `fillfactor` 90 thay vì 50 trong `runBloat` và so kích thước
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
