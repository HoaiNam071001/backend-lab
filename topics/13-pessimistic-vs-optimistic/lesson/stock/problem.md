Còn 1 sản phẩm cuối cùng, hai người cùng bấm mua. Code đọc tồn kho, kiểm tra, rồi ghi số mới:

```timeline
{
  "title": "Đọc rồi ghi, không khóa",
  "lanes": ["Khách A", "Khách B"],
  "mem": {"tồn kho": 1, "đơn đã bán": 0},
  "steps": [
    {"lane": 0, "kind": "read", "text": "đọc tồn kho → 1", "note": "Còn hàng."},
    {"lane": 1, "kind": "read", "text": "đọc tồn kho → 1", "note": "B cũng thấy còn hàng."},
    {"lane": 0, "kind": "write", "text": "ghi tồn kho = 0", "set": {"tồn kho": 0, "đơn đã bán": 1}},
    {"lane": 1, "kind": "write", "text": "ghi tồn kho = 0", "set": {"tồn kho": 0, "đơn đã bán": 2}, "note": "B ghi dựa trên số 1 đã cũ."}
  ],
  "end": {"ok": false, "text": "Có 1 sản phẩm mà bán được 2 đơn"}
}
```

Chủ đề 12 giải bài này bằng mutex. Nhưng service chạy nhiều instance thì mutex vô dụng, phải để **database** giữ trật tự. Có hai lối suy nghĩ:

- **Bi quan:** "chắc chắn sẽ có người tranh", nên khóa trước khi làm. Như phòng thử đồ: vào là chốt cửa.
- **Lạc quan:** "chắc không ai tranh đâu", cứ làm, tới lúc ghi mới kiểm tra có ai chen vào không. Như sửa chung tài liệu: lúc lưu mới báo "đã có người sửa".
