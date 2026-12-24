<!-- status: todo -->
<!-- prepared: yes -->
# 49. Backup và khôi phục (PITR)

- Nhóm: Database sâu
- Mức độ: medium

## Mục tiêu

pg_basebackup và WAL archive (wal-g hoặc pgBackRest), khôi phục về một thời điểm, tự động kiểm tra backup bằng cách restore thật.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Chạy `pitr.sh`, rồi bỏ dòng đặt điểm dừng và chạy lại. Còn bao nhiêu đơn?
- [ ] Bài `verify`: nghĩ ra kiểu hỏng thứ năm mà cả ba cách kiểm tra đều bỏ sót
- [ ] Hỏi trong dự án thật của bạn: lần khôi phục thử gần nhất là khi nào?
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
