<!-- status: todo -->
<!-- prepared: yes -->
# 39. Multi-tenancy

- Nhóm: Thiết kế hệ thống
- Mức độ: hard

## Mục tiêu

Tách theo schema, theo dòng (row-level security), theo database; đánh đổi.

## Đã soạn sẵn

- [x] 3 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `leak`: thêm một câu `INSERT` ghi đơn cho khách khác. Luật hiện tại có chặn không? Tìm hiểu `WITH CHECK`
- [ ] Viết hàm `WithTenant(ctx, tenantID, func(tx) error)` và test cho trường hợp quên khai báo
- [ ] Kiểm tra dự án của bạn: ứng dụng đang đăng nhập database bằng role gì?
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
