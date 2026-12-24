<!-- status: todo -->
<!-- prepared: yes -->
# 25. Saga

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: hard

## Mục tiêu

Orchestration vs choreography, bù trừ khi lỗi giữa chừng.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Thêm bước "gửi email xác nhận" vào `flow`. Đặt ở đâu, và bước hoàn lại của nó là gì?
- [ ] Viết lại bài `order` theo kiểu choreography: mỗi dịch vụ nghe sự kiện của dịch vụ trước. So xem tìm một đơn bị kẹt khó hơn bao nhiêu
- [ ] Bài `undo`: thêm nhóm "hoàn, trừ, hoàn" vào `arrivals`. Đoán trước ba bản ra sao
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
