<!-- status: todo -->
# 51. Rollout cấu hình an toàn

- Nhóm: Độ tin cậy trong hệ thống phân tán
- Mức độ: hard

## Mục tiêu

Validate cấu hình trước khi phát tán, giới hạn kích thước, giữ bản tốt cuối cùng, fail-open hay fail-closed, canary.

## Việc cần làm

- [ ] Viết bản naive (cố ý làm ngây thơ hoặc sai) trong `naive/`
- [ ] Viết test hoặc script tái hiện vấn đề, có kết quả chứng minh
- [ ] Viết bản đã sửa trong `solution/`, thử ít nhất hai cách nếu có
- [ ] Đo trước và sau (benchmark, load test, hoặc EXPLAIN), ghi số liệu vào NOTES.md
- [ ] Điền NOTES.md: vấn đề, các cách đã thử, cách chọn và vì sao, đánh đổi

## Xong khi

Có test hoặc số liệu chứng minh vấn đề tồn tại ở bản naive và biến mất ở bản solution.
