<!-- status: todo -->
<!-- prepared: yes -->
# 52. Hot key và request coalescing

- Nhóm: Cache và hiệu năng
- Mức độ: hard

## Mục tiêu

Nhiều request đọc cùng một key: gộp bằng singleflight ở lớp service, giới hạn đồng thời theo key.

## Đã soạn sẵn

- [x] 3 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `routing`: tính trước p99 khi có 200 server, rồi giải thích vì sao tăng gần thẳng theo số server
- [ ] Bài `key-limit`: thêm một kênh nóng thứ hai. Giới hạn 3 còn đủ bảo vệ các kênh khác không?
- [ ] Viết bộ đếm "10 key được hỏi nhiều nhất trong 10 giây qua"
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
