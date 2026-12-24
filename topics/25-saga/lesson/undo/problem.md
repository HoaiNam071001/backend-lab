Bạn đã có saga, đã có lệnh hoàn tiền. Nhưng lệnh đi qua mạng, và mạng có hai tật:

- **Gửi trùng.** Không nhận được trả lời thì bên gửi gửi lại.
- **Tới ngược thứ tự.** Gửi A trước B, bên nhận thấy B trước A.

Tật thứ hai nghe lạ, nhưng xảy ra thế này:

```timeline
{
  "title": "Lệnh hoàn tiền tới trước lệnh trừ tiền",
  "lanes": ["Saga", "Mạng", "Ví"],
  "mem": {"ví khách": 100},
  "steps": [
    {"lane": 0, "kind": "send", "text": "trừ 100"},
    {"lane": 1, "kind": "wait", "text": "lệnh trừ bị kẹt"},
    {"lane": 0, "kind": "fail", "text": "chờ quá lâu, coi như lỗi", "note": "Không biết ví đã trừ hay chưa, nên cứ hoàn cho chắc. Quyết định đúng."},
    {"lane": 0, "kind": "send", "text": "hoàn 100"},
    {"lane": 2, "kind": "info", "text": "hoàn gì? có trừ đâu", "note": "Bỏ qua."},
    {"lane": 1, "kind": "send", "text": "lệnh trừ hết kẹt, giờ mới tới"},
    {"lane": 2, "kind": "write", "text": "trừ 100", "set": {"ví khách": 0}}
  ],
  "end": {"ok": false, "text": "Đơn đã hủy mà khách vẫn bị trừ tiền"}
}
```

Bài này có 90 đơn, **đơn nào cũng bị hủy**. Một phần ba tới đúng thứ tự, một phần ba bị gửi lệnh hoàn hai lần, một phần ba có lệnh hoàn tới trước.
