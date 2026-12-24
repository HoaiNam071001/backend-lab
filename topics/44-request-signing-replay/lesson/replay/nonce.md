```go
sig := sign(body, nonce, timestamp)
if abs(now - timestamp) > window { return 401 }     // quá cũ
if !nonces.Use(nonce, 2*window)  { return 401 }     // đã dùng rồi
```

**Nonce** là một chuỗi ngẫu nhiên chỉ dùng một lần, như số sê-ri trên vé. Server nhớ những số đã dùng.

```timeline
{
  "title": "Mỗi vé chỉ vào cửa một lần",
  "lanes": ["Request", "Ngân hàng"],
  "mem": {"nonce đã dùng": "chưa có"},
  "steps": [
    {"lane": 0, "kind": "send", "text": "bản thật, nonce a1"},
    {"lane": 1, "kind": "ok", "text": "a1 mới → chuyển tiền", "set": {"nonce đã dùng": "a1"}},
    {"lane": 0, "kind": "retry", "text": "bản gửi lại, nonce a1"},
    {"lane": 1, "kind": "fail", "text": "a1 đã dùng → 401"},
    {"lane": 0, "kind": "send", "text": "khách chuyển thêm lần nữa, nonce b7"},
    {"lane": 1, "kind": "ok", "text": "b7 mới → chuyển tiền", "set": {"nonce đã dùng": "a1, b7"}, "note": "Nội dung giống hệt, nhưng là một ý định mới."}
  ],
  "end": {"ok": true, "text": "Chặn hết bản gửi lại, không chặn oan bản thật"}
}
```

👉 **0 bản** lọt qua, và request thật thứ hai vẫn được nhận.

**Vì sao cần cả hai?** Chỉ có nonce thì phải nhớ **mãi mãi**. Có timestamp thì chỉ cần nhớ vài phút, vì bản cũ hơn đã bị timestamp chặn.

**Kiểm tra và ghi nhớ phải là một bước.** Kiểm tra trước, ghi sau thì hai bản gửi lại tới cùng lúc đều lọt (lại là chủ đề 12). Trong bài, 20 bản được gửi song song. Nhiều instance thì dùng Redis:

```
SET nonce:a1 1 NX EX 600
```
