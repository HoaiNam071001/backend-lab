Server vừa khởi động lại xong, hoàn toàn khỏe mạnh. Nó phục vụ được 1.000 request mỗi giây. 500 client bị đứt kết nối lúc nãy cùng gọi lại **ngay một lúc**.

Tính nhẩm: 500 client chỉ cần nửa giây là xong. Thực tế có xong không còn tùy vào **cách client retry**.

```timeline
{
  "title": "Retry dồn dập giết server vừa sống lại",
  "lanes": ["500 client", "Server"],
  "mem": {"đã phục vụ": 0, "việc dồn": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "500 request cùng lúc"},
    {"lane": 1, "kind": "ok", "text": "nhận 20, từ chối 480", "set": {"đã phục vụ": 20}, "note": "Từ chối cũng tốn công: nhận kết nối, đọc request, trả lỗi."},
    {"lane": 0, "kind": "retry", "text": "480 gọi lại ngay"},
    {"lane": 1, "kind": "fail", "text": "bận từ chối, không phục vụ được ai", "set": {"việc dồn": "tăng mãi"}},
    {"lane": 0, "kind": "retry", "text": "480 gọi lại ngay"},
    {"lane": 1, "kind": "fail", "text": "vẫn 20", "note": "Toàn bộ sức lực dành để nói KHÔNG."}
  ],
  "end": {"ok": false, "text": "Sự cố đã hết, nhưng retry giữ cho nó tiếp diễn"}
}
```

Hiện tượng này gọi là **retry storm**. Trong bài, từ chối một request tốn bằng 1/10 công phục vụ một request.
