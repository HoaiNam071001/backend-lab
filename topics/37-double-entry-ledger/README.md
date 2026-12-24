<!-- status: todo -->
<!-- prepared: yes -->
# 37. Ledger bút toán kép

- Nhóm: Thiết kế hệ thống
- Mức độ: hard

## Mục tiêu

Dữ liệu bất biến, số dư suy ra từ bút toán, snapshot để tăng tốc.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Thêm tài khoản "doanh thu phí" và ghi bút toán ba dòng cho lần chuyển có phí. Tổng còn bằng 0 không?
- [ ] Bài `snapshot`: bỏ câu `FOR SHARE` ở người ghi, giữ `FOR UPDATE` ở job chụp. Đoán kết quả rồi chạy lại
- [ ] Thêm kiểm tra không cho số dư âm, và viết test hai người cùng rút tiền
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
