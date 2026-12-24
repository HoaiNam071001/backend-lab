Tải gấp đôi sức xử lý. Request xếp hàng, chờ mỗi lúc một lâu. Client chỉ chờ 300 ms rồi bỏ đi.

Nhưng request của họ **vẫn nằm trong hàng**. Server không biết họ đã đi, nên tới lượt vẫn làm đầy đủ, rồi gửi câu trả lời vào khoảng không.

```timeline
{
  "title": "Nấu món cho khách đã về",
  "lanes": ["Khách", "Server"],
  "mem": {"khách được phục vụ": 0, "món làm ra": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "gọi món"},
    {"lane": 1, "kind": "wait", "text": "còn 500 món phía trước"},
    {"lane": 0, "kind": "fail", "text": "chờ 300 ms, bỏ về"},
    {"lane": 1, "kind": "write", "text": "1 giây sau: nấu món đó", "set": {"món làm ra": 1}, "note": "Khách tiếp theo cũng đang chờ, và cũng sẽ về trước khi tới lượt."},
    {"lane": 1, "kind": "write", "text": "nấu món tiếp theo …", "set": {"món làm ra": 2}}
  ],
  "end": {"ok": false, "text": "Bếp chạy hết công suất, không ai được ăn"}
}
```

Biểu đồ lúc này rất dễ đánh lừa: CPU 100%, thông lượng cao nhất từ trước tới nay, còn khách thì toàn lỗi. Số đáng nhìn là **goodput**: số việc xong mà **còn có người nhận**.

Chủ đề 14 giải bằng cách giới hạn hàng đợi. Bài này là cách khác: vẫn nhận, nhưng **bỏ đúng lúc**. Chủ động bỏ bớt việc khi quá tải gọi là **load shedding**.
