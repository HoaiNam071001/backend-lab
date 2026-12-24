<!-- status: todo -->
<!-- prepared: yes -->
# 28. Đối soát dữ liệu

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: medium

## Mục tiêu

Job so khớp giữa hai nguồn, phát hiện và phân loại sai lệch.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Viết bài `detect` bằng một câu `FULL OUTER JOIN`. Thay `IS DISTINCT FROM` bằng `<>` thì mất loại nào?
- [ ] Làm bản nhiều tầng: nhóm 10.000 lệch thì chia tiếp thành 10 nhóm 1.000. Kéo về ít hơn bao nhiêu dòng?
- [ ] Bài `timing`: tăng độ trễ tối đa lên quá 30 phút (sửa `Max` trong code). Bản nào hỏng trước?
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
