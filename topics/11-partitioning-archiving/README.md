<!-- status: todo -->
<!-- prepared: yes -->
# 11. Partitioning và archiving

- Nhóm: Database sâu
- Mức độ: hard

## Mục tiêu

Partition theo thời gian, drop partition cũ, ảnh hưởng đến query plan.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Cần Postgres đang chạy: `make up`. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Chạy `archive` với 600.000 rồi 3.000.000 dòng. Cách nào chậm theo cỡ bảng, cách nào không?
- [ ] Ghi một dòng có `created_at` là năm 2030 vào bảng đã chia. Lỗi gì? Thêm `DEFAULT PARTITION` thì sao, và nó có hại gì?
- [ ] Xem `EXPLAIN` của query dùng `now() - interval '30 days'` và tìm dòng `Subplans Removed`
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
