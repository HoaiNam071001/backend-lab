<!-- status: todo -->
<!-- prepared: yes -->
# 33. Cache penetration và bloom filter

- Nhóm: Cache và hiệu năng
- Mức độ: medium

## Mục tiêu

Chặn truy vấn key không tồn tại.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `tuning`: chạy với 10, 15, 20 bit và ghi lại tỉ lệ lọt qua
- [ ] Viết test chứng minh bloom filter không bao giờ quên phần tử đã thêm (đã có `TestBloomNeverForgets`, thử viết lại mà không nhìn)
- [ ] Tính: 1 tỷ email, chấp nhận lọt 0,1%, cần bao nhiêu RAM?
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
