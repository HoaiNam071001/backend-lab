<!-- status: todo -->
<!-- prepared: yes -->
# 01. Connection pool cạn

- Nhóm: Database sâu
- Mức độ: medium

## Mục tiêu

Tái hiện hệ thống treo khi pool cạn, tune MaxOpenConns/MaxIdleConns/ConnMaxLifetime, đo bằng load test.

## Đã soạn sẵn

- [x] 3 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Chạy bài `hold-during-io` với 200 request: vì sao bản tăng pool cũng thất bại? Tính bằng công thức trước rồi mới chạy
- [ ] Mở một service Go của bạn, tìm chỗ gọi HTTP bên trong transaction
- [ ] Đo bằng load test thật: viết một HTTP handler nhỏ dùng pool 5 connection rồi bắn tải bằng k6 (chủ đề 34)
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
