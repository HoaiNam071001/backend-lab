### Khi nào dùng con trỏ

- Hàm cần **sửa** struct của người gọi.
- Struct chứa thứ không được copy, như `sync.Mutex`.
- Struct thật sự lớn, và bạn đã đo.
- Cần phân biệt "không có" với "giá trị 0" (dùng `nil`).

"Cho nhanh" không nằm trong danh sách này.

### Đừng đi quá xa

API gọi DB mất 5 ms thì 30 ns không ai thấy. Chỉ lo chuyện này ở vòng lặp nóng, sau khi profile (chủ đề 35) chỉ vào `runtime.mallocgc`.

### Câu hỏi phỏng vấn hay gặp

- Stack khác heap ở đâu? Ai quyết định biến nằm ở đâu trong Go?
- Vì sao trả về con trỏ tới biến cục bộ là an toàn trong Go mà nguy hiểm trong C?
- Kể vài cách làm một biến thoát lên heap. (Trả con trỏ, đưa vào interface, closure sống lâu, slice có kích thước chỉ biết lúc chạy.)
