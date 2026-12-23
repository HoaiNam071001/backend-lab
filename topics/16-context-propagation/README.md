<!-- status: todo -->
<!-- prepared: yes -->
# 16. context xuyên các tầng

- Nhóm: Concurrency trong Go
- Mức độ: medium

## Mục tiêu

Cancel lan truyền, timeout từng tầng, xử lý client ngắt kết nối giữa chừng.

## Đã soạn sẵn

- [x] 3 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Tìm mọi `context.Background()` trong dự án của bạn. Chỗ nào thật sự cần?
- [ ] Bài `timeout-budget`: viết bản gọi ba dịch vụ song song bằng errgroup và so với bản chia ngân sách
- [ ] Chạy `SELECT pg_sleep(10)` qua pgx rồi hủy ctx. Xem `pg_stat_activity` để kiểm tra query có dừng thật không
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
