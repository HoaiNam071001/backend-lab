Bạn chạy load test. Giữa chừng, server **đứng hình 2 giây**. Báo cáo ghi: p99 = 1 ms. Tuyệt vời?

(**p99** = 99% request nhanh hơn con số này. p99 = 1 ms nghĩa là cứ 100 người thì 99 người chờ dưới 1 ms.)

```timeline
{
  "title": "Công cụ đo lịch sự quá",
  "lanes": ["Công cụ đo", "Server", "Người dùng thật"],
  "steps": [
    {"lane": 0, "kind": "send", "text": "request số 1.000"},
    {"lane": 1, "kind": "wait", "text": "đứng hình 2 giây"},
    {"lane": 0, "kind": "wait", "text": "chờ trả lời, không gửi thêm gì", "note": "Đáng lẽ trong 2 giây này phải gửi 200 request."},
    {"lane": 2, "kind": "fail", "text": "200 người vẫn bấm, và đều phải chờ"},
    {"lane": 1, "kind": "ok", "text": "sống lại"},
    {"lane": 0, "kind": "info", "text": "ghi nhận: 1 request chậm"}
  ],
  "end": {"ok": false, "text": "200 người khổ, báo cáo ghi 1"}
}
```

Công cụ đo **ngừng gửi đúng lúc server chậm**. Nó vô tình phối hợp với server để giấu sự cố. Tên của lỗi này là **coordinated omission**.
