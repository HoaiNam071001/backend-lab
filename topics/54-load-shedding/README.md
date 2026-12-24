<!-- status: todo -->
<!-- prepared: yes -->
# 54. Load shedding và chống sập dây chuyền

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: hard

## Mục tiêu

Quá tải lan qua các service; admission control, ưu tiên request, giới hạn hàng đợi, trả 503 sớm.

## Đã soạn sẵn

- [x] 3 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Bài `cascade`: với 3, 4 và 10 máy, tìm tải cao nhất mà cụm vẫn chịu được một máy hỏng khi nhận hết
- [ ] Bài `priority`: thêm mức thứ ba và cách chia 9 thanh toán : 1 thống kê
- [ ] Liệt kê các API trong dự án của bạn và xếp vào bốn mức quan trọng
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
