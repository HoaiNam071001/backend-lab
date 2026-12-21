<!-- status: todo -->
# 16. context xuyên các tầng

- Nhóm: Concurrency trong Go
- Mức độ: medium

## Mục tiêu

Cancel lan truyền, timeout từng tầng, xử lý client ngắt kết nối giữa chừng.

## Việc cần làm

- [ ] Viết bản naive (cố ý làm ngây thơ hoặc sai) trong `naive/`
- [ ] Viết test hoặc script tái hiện vấn đề, có kết quả chứng minh
- [ ] Viết bản đã sửa trong `solution/`, thử ít nhất hai cách nếu có
- [ ] Đo trước và sau (benchmark, load test, hoặc EXPLAIN), ghi số liệu vào NOTES.md
- [ ] Điền NOTES.md: vấn đề, các cách đã thử, cách chọn và vì sao, đánh đổi

## Xong khi

Có test hoặc số liệu chứng minh vấn đề tồn tại ở bản naive và biến mất ở bản solution.
