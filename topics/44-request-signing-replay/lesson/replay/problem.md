Request đã ký đầy đủ, sửa một ký tự là lộ. Vậy kẻ xấu **không sửa gì cả**. Hắn chép lại nguyên xi rồi gửi thêm 20 lần.

```timeline
{
  "title": "Gửi lại nguyên xi",
  "lanes": ["Shop", "Kẻ xấu", "Ngân hàng"],
  "mem": {"đã chuyển": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "chuyển 10, chữ ký đúng"},
    {"lane": 2, "kind": "write", "text": "chữ ký đúng → chuyển", "set": {"đã chuyển": 10}},
    {"lane": 1, "kind": "read", "text": "chép lại request"},
    {"lane": 1, "kind": "retry", "text": "gửi lại y hệt"},
    {"lane": 2, "kind": "fail", "text": "chữ ký đúng → chuyển", "set": {"đã chuyển": 20}, "note": "Với ngân hàng, bản này không khác gì bản thật, vì nó chính là bản thật."}
  ],
  "end": {"ok": false, "text": "Gửi bao nhiêu lần, chuyển bấy nhiêu lần"}
}
```

Đây là **replay attack**. Chữ ký trả lời "ai gửi, có bị sửa không". Nó không trả lời "**đã dùng chưa**".

Như tấm séc thật: chữ ký đúng, nhưng phải có cách để không rút được hai lần.
