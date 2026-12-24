<!-- status: todo -->
<!-- prepared: yes -->
# 08. Hot row contention

- Nhóm: Database sâu
- Mức độ: hard

## Mục tiêu

Nhiều request cùng cập nhật một dòng; giảm tranh chấp bằng sharded counter, batching.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Chạy `sharded` với 1, 4, 16, 64 ngăn và vẽ đường thông lượng. Tới đâu thì thêm ngăn không còn ích?
- [ ] Trong lúc bản `single-row` chạy, mở `make psql` và xem `wait_event_type` trong `pg_stat_activity`
- [ ] Viết job đếm lại bộ đếm từ bảng `likes`, để bản gom trong RAM tự sửa sau khi server chết
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
