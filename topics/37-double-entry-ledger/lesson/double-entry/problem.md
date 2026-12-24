Ví điện tử, 10 người, mỗi người 1 triệu đồng. Tổng là **10 triệu**. Chuyển qua chuyển lại bao nhiêu lần thì tổng cũng phải là 10 triệu.

Hai chuyện chắc chắn sẽ xảy ra ở production:

1. **Server chết** đúng lúc đang chuyển.
2. **Code có lỗi**: ai đó trừ phí 1.000 đồng của người nhận mà quên ghi phí đó đi đâu.

```timeline
{
  "title": "Một con số không kể được chuyện gì",
  "lanes": ["Code chuyển tiền", "Ví An", "Ví Bình"],
  "mem": {"An": 1000000, "Bình": 1000000, "tổng": 2000000},
  "steps": [
    {"lane": 0, "kind": "send", "text": "chuyển 10.000, An → Bình"},
    {"lane": 1, "kind": "write", "text": "−10.000", "set": {"An": 990000, "tổng": 1990000}},
    {"lane": 2, "kind": "write", "text": "+9.000 (lỡ trừ phí)", "set": {"Bình": 1009000, "tổng": 1999000}},
    {"lane": 0, "kind": "info", "text": "không có lỗi nào được báo"},
    {"lane": 0, "kind": "fail", "text": "cuối tháng: thiếu 1.000, ở đâu?", "note": "Cột balance chỉ có con số hiện tại. Quá khứ đã bị ghi đè."}
  ],
  "end": {"ok": false, "text": "Tiền mất, và không có gì để lần theo"}
}
```

Kế toán gặp vấn đề này từ hơn 500 năm trước, và câu trả lời của họ vẫn dùng tốt: **bút toán kép**. Tiền không tự sinh ra hay mất đi, nó chỉ đi từ chỗ này sang chỗ khác. Ghi cả hai đầu.
