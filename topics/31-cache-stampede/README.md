<!-- status: todo -->
<!-- prepared: yes -->
# 31. Cache stampede

- Nhóm: Cache và hiệu năng
- Mức độ: medium

## Mục tiêu

Tái hiện thundering herd, sửa bằng singleflight, lock, TTL jitter.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `hot-key`: tăng **Số server** lên. Khi nào singleflight không còn đủ?
- [ ] Bài `same-ttl`: tăng mức lệch lên ±50%. Giây đông nhất thành bao nhiêu?
- [ ] Viết lại bản `stale` bằng `golang.org/x/sync/singleflight` với goroutine thật
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
