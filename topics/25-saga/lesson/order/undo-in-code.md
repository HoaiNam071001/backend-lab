```go
if err := ship(order); err != nil {
    refund(order)       // hoàn tiền
    release(order)      // trả hàng về kho
}
```

👉 Còn **8 khách** mất tiền. Đúng bằng **8 lần server chết**.

```timeline
{
  "title": "Kế hoạch hoàn tiền nằm trong RAM",
  "lanes": ["Server", "Ví", "Vận chuyển"],
  "mem": {"ví khách": 100},
  "steps": [
    {"lane": 0, "kind": "send", "text": "trừ 100"},
    {"lane": 1, "kind": "ok", "text": "COMMIT", "set": {"ví khách": 0}},
    {"lane": 0, "kind": "fail", "text": "server chết", "note": "Deploy bản mới, hết RAM, máy hỏng: chuyện hằng tuần."},
    {"lane": 0, "kind": "info", "text": "server bật lại", "note": "Không còn biến nào, không còn dòng code nào đang chạy dở. Không ai biết đơn này từng tồn tại."}
  ],
  "end": {"ok": false, "text": "Tiền đã trừ, không ai nhớ để hoàn"}
}
```

`defer`, `try/catch` hay `finally` cũng thua, vì chúng chết cùng server.

Thử đổi **Cứ mấy đơn thì server chết một lần** thành 5: 40 lần chết, 40 khách mất tiền.
