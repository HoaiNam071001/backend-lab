Bút toán kép không có cột số dư. Muốn biết số dư thì **cộng lại mọi dòng**. Tài khoản có 300.000 bút toán thì mỗi lần mở app là cộng 300.000 số.

Cách tự nhiên: thỉnh thoảng **chụp lại** số dư, lần sau chỉ cộng phần phát sinh thêm. Như sao kê ngân hàng có dòng "số dư đầu kỳ".

> số dư = số đã chụp + tổng các bút toán **sau** mốc chụp

"Sau mốc" là sau cái gì? Dùng id lớn nhất lúc chụp nhé?

```timeline
{
  "title": "Id nhỏ hơn không có nghĩa là xong trước",
  "lanes": ["Lan (+500.000)", "Minh (+200.000)", "Job chụp số dư"],
  "mem": {"mốc": "", "số chụp": ""},
  "steps": [
    {"lane": 0, "kind": "write", "text": "INSERT, được id 300001", "note": "Chưa commit, chưa ai thấy dòng này."},
    {"lane": 1, "kind": "write", "text": "INSERT, được id 300002"},
    {"lane": 1, "kind": "ok", "text": "COMMIT"},
    {"lane": 2, "kind": "read", "text": "id lớn nhất thấy được: 300002", "set": {"mốc": 300002, "số chụp": "thiếu Lan"}},
    {"lane": 0, "kind": "ok", "text": "COMMIT", "note": "Muộn hơn, nhưng id lại nhỏ hơn mốc."},
    {"lane": 2, "kind": "fail", "text": "từ giờ chỉ cộng id > 300002"}
  ],
  "end": {"ok": false, "text": "500.000 của Lan không nằm trong số chụp, cũng không nằm trong phần cộng thêm"}
}
```
