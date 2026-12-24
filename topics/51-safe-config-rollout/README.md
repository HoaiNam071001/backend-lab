<!-- status: todo -->
<!-- prepared: yes -->
# 51. Rollout cấu hình an toàn

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: hard

## Mục tiêu

Validate cấu hình trước khi phát tán, giới hạn kích thước, giữ bản tốt cuối cùng, fail-open hay fail-closed, canary.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `bad-file`: thêm trường hợp file **rỗng**. Bản nào xử lý được?
- [ ] Thêm kiểm tra "số luật tăng quá 50% so với bản trước thì từ chối". Nó bắt được gì mà trần 200 không bắt được?
- [ ] Bài `canary`: tìm mức chặn nhầm nhỏ nhất mà canary còn phát hiện được
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
