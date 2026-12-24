Một token **đã dùng rồi** mà còn có người đưa ra, thì chắc chắn có **hai bản** đang lưu hành. Không biết ai là kẻ trộm, nên hủy **cả nhóm** token sinh ra từ lần đăng nhập đó:

```go
if used[token] {
    revokeFamily(token.Family)    // cả chủ lẫn trộm đều bị đá ra
    return ErrLoginAgain
}
```

👉 Kẻ trộm bị đá ra sau **8 giờ**. Chủ tài khoản đăng nhập lại **1 lần**.

```timeline
{
  "title": "Hai người cùng cầm một chìa",
  "lanes": ["Chủ tài khoản", "Server", "Kẻ trộm"],
  "steps": [
    {"lane": 2, "kind": "send", "text": "đổi token số 1"},
    {"lane": 1, "kind": "ok", "text": "đây, token số 2"},
    {"lane": 0, "kind": "send", "text": "đổi token số 1", "note": "Chủ không biết số 1 đã bị đổi."},
    {"lane": 1, "kind": "fail", "text": "số 1 đổi rồi mà? Hủy cả nhóm"},
    {"lane": 2, "kind": "fail", "text": "số 2 không dùng được nữa"},
    {"lane": 0, "kind": "ok", "text": "đăng nhập lại bằng mật khẩu"}
  ],
  "end": {"ok": true, "text": "Kẻ trộm không có mật khẩu nên không vào lại được"}
}
```
