<!-- status: done -->
<!-- prepared: yes -->
# 12. Race condition

- Nhóm: Concurrency trong Go
- Mức độ: medium

## Mục tiêu

Tái hiện bằng nhiều goroutine, bắt bằng go test -race, sửa bằng mutex/atomic.

## Việc cần làm

- [x] Thí nghiệm chạy trên giao diện: `experiment.go` (naive và các bản sửa là các variant)
- [x] Test chứng minh: `experiment_test.go`
- [x] Nhiều cách sửa (xem các variant)
- [x] Đo trước và sau (benchmark, load test, hoặc EXPLAIN), ghi số liệu vào NOTES.md
- [x] Điền NOTES.md: vấn đề, các cách đã thử, cách chọn và vì sao, đánh đổi

## Xong khi

Có test hoặc số liệu chứng minh vấn đề tồn tại ở bản naive và biến mất ở bản solution.
