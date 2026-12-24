<!-- status: todo -->
<!-- prepared: yes -->
# 48. XID wraparound

- Nhóm: Database sâu
- Mức độ: hard

## Mục tiêu

Đốt XID nhanh trên Postgres, theo dõi age(datfrozenxid), giữ long transaction để chặn autovacuum, cảnh báo trước khi DB dừng nhận ghi.

## Đã soạn sẵn

- [x] 3 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `age`: thay transaction bỏ quên bằng một transaction đã PREPARE (chủ đề 26). Câu nào tìm ra nó?
- [ ] Đo tốc độ đốt XID của một database thật bằng câu trong bài `burn-rate`, tính ra còn bao nhiêu ngày
- [ ] Đọc postmortem của Sentry và trả lời: cảnh báo nào đã có thể báo trước cho họ?
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
