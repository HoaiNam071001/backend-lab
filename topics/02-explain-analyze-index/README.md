<!-- status: todo -->
<!-- prepared: yes -->
# 02. Đọc EXPLAIN ANALYZE và index

- Nhóm: Database sâu
- Mức độ: medium

## Mục tiêu

Composite, covering, partial index; thứ tự cột; khi nào planner chọn seq scan thay vì index scan.

## Đã soạn sẵn

- [x] 3 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Chạy `composite` với 1.000.000 dòng. Cách nào tăng số trang theo cỡ bảng, cách nào đứng yên?
- [ ] Lấy một query chậm trong dự án của bạn, chạy `EXPLAIN (ANALYZE, BUFFERS)` và tìm ba dấu hiệu trong bài
- [ ] Vào `make psql`, thử `WHERE date_trunc('day', created_at) = ...` và viết lại để dùng được index
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
