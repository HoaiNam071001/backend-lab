<!-- status: doing -->
# 05. Isolation level thực tế

- Nhóm: Database sâu
- Mức độ: hard

## Mục tiêu

Tái hiện lost update, write skew, phantom ở read committed, repeatable read, serializable.

## Việc cần làm

- [x] Thí nghiệm chạy trên giao diện: `experiment.go` (naive và các bản sửa là các variant)
- [x] Test chứng minh: `experiment_test.go`
- [x] Nhiều cách sửa (xem các variant)
- [ ] Đo trước và sau (benchmark, load test, hoặc EXPLAIN), ghi số liệu vào NOTES.md
- [ ] Điền NOTES.md: vấn đề, các cách đã thử, cách chọn và vì sao, đánh đổi

## Xong khi

Có test hoặc số liệu chứng minh vấn đề tồn tại ở bản naive và biến mất ở bản solution.
