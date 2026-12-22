Bài cơ bản kết luận "đếm thì dùng atomic". Nhưng atomic chỉ bảo vệ **một** biến. Chuyện gì xảy ra khi dữ liệu là **hai biến phải khớp nhau**?

Ví dụ ngoài đời: chuyển tiền từ tài khoản A sang B. Trừ A rồi cộng B. Bản thân mỗi phép đều là atomic.

```timeline
{
  "title": "Chuyển 100 từ A sang B, mỗi phép là một lệnh atomic",
  "lanes": ["Người chuyển tiền", "Kiểm toán"],
  "mem": {"A": 500, "B": 500, "A + B": 1000},
  "steps": [
    {"lane": 0, "kind": "write", "text": "A.Add(-100)", "set": {"A": 400, "A + B": 900}, "note": "Tiền đã rời A..."},
    {"lane": 1, "kind": "read", "text": "đọc A → 400", "note": "Kiểm toán chen vào đúng lúc này."},
    {"lane": 1, "kind": "read", "text": "đọc B → 500"},
    {"lane": 1, "kind": "fail", "text": "tổng = 900 ✗", "note": "Kiểm toán báo mất 100 đồng. Báo cáo sai, có thể kích hoạt cảnh báo gian lận."},
    {"lane": 0, "kind": "write", "text": "B.Add(+100)", "set": {"B": 600, "A + B": 1000}, "note": "...giờ mới tới B. Tổng lại đúng."}
  ],
  "end": {"ok": false, "text": "Trạng thái cuối đúng, nhưng có lúc người khác nhìn thấy trạng thái sai"}
}
```

Đây là điểm khó thấy: **test chỉ kiểm tra kết quả cuối sẽ luôn xanh**. Lỗi chỉ lộ ra ở những người đọc giữa chừng: báo cáo, API trả số dư, job đối soát.
