Ba năm trước, sự kiện nạp tiền ghi bằng **nghìn đồng**. Giờ ghi bằng **đồng**:

```json
{"v": 1, "data": {"amount": 50}}
{"v": 2, "data": {"amount": 50000}}
```

Với bảng thường thì viết một câu `UPDATE` là đổi hết. Sự kiện thì **không sửa**: nó là lịch sử, và nhiều nơi khác có thể đã đọc.

Mà event sourcing lại hay đọc từ đầu. Nghĩa là code hôm nay phải hiểu được **mọi** kiểu sự kiện từng tồn tại.

```timeline
{
  "title": "Cùng một trường, hai ý nghĩa",
  "lanes": ["Sự kiện", "Code hôm nay"],
  "mem": {"số dư": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "v2: amount = 50000"},
    {"lane": 1, "kind": "write", "text": "+ 50.000 đồng", "set": {"số dư": 50000}},
    {"lane": 0, "kind": "send", "text": "v1: amount = 50"},
    {"lane": 1, "kind": "write", "text": "+ 50 đồng", "set": {"số dư": 50050}, "note": "Đáng lẽ là 50 nghìn. JSON hợp lệ, kiểu dữ liệu đúng, không có lỗi nào."}
  ],
  "end": {"ok": false, "text": "Thiếu 49.950 đồng, trong im lặng"}
}
```
