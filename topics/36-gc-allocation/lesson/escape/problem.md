"Struct này 32 byte, trả về con trỏ cho khỏi copy." Nghe hợp lý. Con trỏ chỉ 8 byte.

Nhưng con trỏ đó **trỏ vào đâu**? Go có hai chỗ để đồ:

- **Stack**: như mặt bàn làm việc. Hàm xong thì gạt sạch, gần như miễn phí.
- **Heap**: như kho chung. Phải xin chỗ, và phải có GC đi dọn.

```timeline
{
  "title": "Con trỏ sống lâu hơn hàm tạo ra nó",
  "lanes": ["Người gọi", "newMoney()", "Heap"],
  "mem": {"object trên heap": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "gọi newMoney()"},
    {"lane": 1, "kind": "write", "text": "tạo Money, trả về &Money"},
    {"lane": 1, "kind": "info", "text": "hàm xong, stack của nó bị xóa", "note": "Nếu Money nằm trên stack thì con trỏ vừa trả về trỏ vào chỗ đã bị xóa."},
    {"lane": 2, "kind": "write", "text": "nên compiler đặt Money lên heap", "set": {"object trên heap": 1}},
    {"lane": 0, "kind": "read", "text": "đọc một lần rồi bỏ"},
    {"lane": 2, "kind": "wait", "text": "nằm chờ GC tới dọn"}
  ],
  "end": {"ok": false, "text": "Tiết kiệm 24 byte copy, trả bằng một lần xin heap"}
}
```

Việc compiler quyết định cái gì phải lên heap gọi là **escape analysis**: biến nào "thoát" ra khỏi hàm thì không ở stack được.
