<!-- status: todo -->
<!-- prepared: yes -->
# 50. Failover và split-brain

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: hard

## Mục tiêu

Tái hiện hai primary cùng nhận ghi khi mạng bị chia cắt (Toxiproxy), quorum, fencing, failover tự động và thủ công.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `split`: kéo thời gian đứt mạng lên 300 giây. Bản nào mất nhiều hơn, bản nào không đổi?
- [ ] Bài `detect`: tăng tỉ lệ mạng rớt lên 5%. Trượt mấy lần liên tiếp là đủ?
- [ ] Giải thích cho người khác vì sao 4 máy không chịu lỗi tốt hơn 3 máy
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
