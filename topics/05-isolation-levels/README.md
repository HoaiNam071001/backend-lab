<!-- status: doing -->
<!-- prepared: yes -->
# 05. Isolation level thực tế

- Nhóm: Database sâu
- Mức độ: hard

## Mục tiêu

Tái hiện lost update, write skew, phantom ở read committed, repeatable read, serializable.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Đặt **Số lần thử lại** về 0 ở bài `lost-update`, rồi giải thích vì sao `SERIALIZABLE` cũng sai
- [ ] Viết luật "mỗi phòng họp chỉ một người đặt trong một khung giờ" bằng ràng buộc `EXCLUDE`, không dùng khóa
- [ ] Mở hai cửa sổ `make psql`, tự gõ lại write skew ở `REPEATABLE READ`
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
