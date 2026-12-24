<!-- status: todo -->
<!-- prepared: yes -->
# 40. Sharding và consistent hashing

- Nhóm: Thiết kế hệ thống
- Mức độ: hard

## Mục tiêu

Cài consistent hashing, thêm node thì bao nhiêu key phải di chuyển.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Viết thêm cách "số ô cố định" (16.384 ô, bảng ô → máy) và so số key phải dời
- [ ] Bài `add-node`: thử 50 và 1.000 điểm mỗi máy, vẽ độ lệch theo số điểm
- [ ] Liệt kê 10 query hay chạy nhất của dự án bạn. Shard theo cột nào thì ít query phải hỏi mọi shard nhất?
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
