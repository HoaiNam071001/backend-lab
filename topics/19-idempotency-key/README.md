<!-- status: todo -->
<!-- prepared: yes -->
# 19. Idempotency key

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: hard

## Mục tiêu

Lưu kết quả, hai request cùng key đến đồng thời, TTL, key bị tái sử dụng với payload khác.

## Đã soạn sẵn

- [x] 3 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `crash`: đặt hạn giữ chỗ 50 ms và cho cổng thanh toán chậm 200 ms. Chuyện gì xảy ra ở từng cách?
- [ ] Thêm job xóa key cũ hơn 24 giờ
- [ ] Viết một HTTP handler đọc header `Idempotency-Key` và trả đúng các mã 409, 422 như bảng trong bài
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
