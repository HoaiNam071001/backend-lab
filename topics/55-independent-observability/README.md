<!-- status: todo -->
<!-- prepared: yes -->
# 55. Monitoring độc lập với hệ thống bị giám sát

- Nhóm: Thiết kế hệ thống
- Mức độ: medium

## Mục tiêu

Khi dịch vụ lõi chết thì metrics và dashboard có chết theo không; tách đường giám sát.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `blind`: vẽ ra giấy mọi thứ mà dashboard của công ty bạn cần để mở được. Cái nào cũng nằm trong hệ thống nó giám sát?
- [ ] Bài `silence`: thêm kiểu hỏng thứ tư "dịch vụ chậm gấp 10 nhưng không lỗi". Luật nào bắt được?
- [ ] Đặt một nhịp tim cho một cron job thật
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
