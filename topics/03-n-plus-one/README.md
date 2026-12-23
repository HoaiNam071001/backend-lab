<!-- status: todo -->
<!-- prepared: yes -->
# 03. N+1 query

- Nhóm: Database sâu
- Mức độ: medium

## Mục tiêu

Phát hiện bằng cách đếm query, sửa bằng batch hoặc join, đo trước và sau.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Chạy với độ trễ mạng 0 rồi 5 ms. Vì sao ở máy mình khó thấy N+1?
- [ ] Gắn một tracer đếm query vào dự án của bạn và viết một test "số query không tăng theo số dòng"
- [ ] Bài `join-explosion`: đổi mỗi đơn chỉ còn 2 sản phẩm và 2 lần thanh toán, đoán tổng sai bao nhiêu trước khi chạy
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
