Hàng đợi có thứ tự: xong message này mới tới message sau. Message số 20 bị hỏng, ví dụ thiếu một trường bắt buộc. Nó sẽ **không bao giờ** xử lý được.

```timeline
{
  "title": "Một chiếc xe chết máy giữa đường một làn",
  "lanes": ["Hàng đợi", "Consumer"],
  "steps": [
    {"lane": 0, "kind": "send", "text": "message 20"},
    {"lane": 1, "kind": "fail", "text": "lỗi: thiếu số tiền"},
    {"lane": 0, "kind": "retry", "text": "message 20, lần 2"},
    {"lane": 1, "kind": "fail", "text": "lỗi: thiếu số tiền"},
    {"lane": 0, "kind": "retry", "text": "message 20, lần 200"},
    {"lane": 1, "kind": "fail", "text": "vẫn lỗi y vậy"},
    {"lane": 0, "kind": "wait", "text": "180 message lành đang chờ phía sau"}
  ],
  "end": {"ok": false, "text": "Một message hỏng, cả hệ thống đứng"}
}
```

Message như vậy gọi là **poison message**. Nhưng không phải lỗi nào cũng thế: trong bài còn có 13 message lỗi **tạm thời** (mạng chập chờn), thử tới lần thứ ba là được.
