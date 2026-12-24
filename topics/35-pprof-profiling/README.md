<!-- status: todo -->
<!-- prepared: yes -->
# 35. Profiling với pprof

- Nhóm: Cache và hiệu năng
- Mức độ: medium

## Mục tiêu

CPU, heap, mutex, flame graph; tìm và sửa một điểm nghẽn thật.

## Đã soạn sẵn

- [x] 2 bài học chạy trên giao diện, code trong `experiment.go`, nội dung trong `lesson/`
- [x] Test chứng minh bản lỗi sai và bản sửa đúng: `experiment_test.go`
- [x] Số đo trước và sau trong `NOTES.md`

## Bạn tự làm

Chỉ cần Go, không cần Docker. Đổi status thành `doing` khi bắt đầu.

- [ ] Học lần lượt từng bài trên giao diện. Đoán kết quả trước khi bấm Chạy
- [ ] Chạy `go test -run '^$' -bench Mask -cpuprofile cpu.out ./topics/35-pprof-profiling/` rồi mở bằng `go tool pprof -http=: cpu.out`, xem flame graph
- [ ] Bài `mutex`: đổi `sync.Mutex` thành `sync.RWMutex`. Đoán trước có nhanh hơn không
- [ ] Lấy profile một dịch vụ thật của bạn trong 10 giây và tìm hàm tốn nhất mà bạn sửa được
- [ ] Trả lời các câu hỏi phỏng vấn ở bước Kết luận mà không nhìn lại bài
- [ ] Điền phần "Rút ra của tôi" trong `NOTES.md`

## Xong khi

Giải thích được cho người khác, bằng lời của mình, vì sao bản lỗi sai và khi nào chọn cách sửa nào.
