<!-- status: todo -->
<!-- prepared: yes -->
# 43. Tracing với OpenTelemetry

- Nhóm: Thiết kế hệ thống
- Mức độ: medium

## Mục tiêu

Trace xuyên nhiều service, tìm request chậm trong chuỗi gọi.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `propagate`: thêm dịch vụ thứ năm được gọi song song với ngân hàng. Cây trông thế nào?
- [ ] Thêm mã trace vào mọi dòng log của bốn dịch vụ
- [ ] Có Docker thì `make up-obs`, dùng OpenTelemetry SDK gửi trace sang Jaeger và so với cây tự vẽ trong bài
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
