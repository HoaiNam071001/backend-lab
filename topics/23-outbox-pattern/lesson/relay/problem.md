Có bảng `outbox` rồi, giờ viết relay. Nghe đơn giản: nhớ id cuối cùng đã gửi, lần sau lấy những dòng lớn hơn.

```timeline
{
  "title": "Số nhỏ hơn lại tới sau",
  "lanes": ["Đơn chậm", "Đơn nhanh", "Relay"],
  "mem": {"đã gửi tới id": 0},
  "steps": [
    {"lane": 0, "kind": "write", "text": "INSERT, được id 5"},
    {"lane": 1, "kind": "write", "text": "INSERT, được id 6"},
    {"lane": 1, "kind": "ok", "text": "COMMIT"},
    {"lane": 2, "kind": "read", "text": "id > 0: chỉ thấy 6", "note": "Dòng 5 chưa COMMIT nên không ai thấy."},
    {"lane": 2, "kind": "send", "text": "gửi 6", "set": {"đã gửi tới id": 6}},
    {"lane": 0, "kind": "ok", "text": "COMMIT"},
    {"lane": 2, "kind": "read", "text": "id > 6: không có gì"}
  ],
  "end": {"ok": false, "text": "Dòng 5 không bao giờ được gửi"}
}
```

Id được phát lúc `INSERT`, còn hiện ra lúc `COMMIT`. Hai thứ tự đó **không giống nhau**.
