Hai cách trên vẫn bắt người dùng **chờ 300 ms**. Cách này thì không ai phải chờ: giữ bản cũ lâu hơn, và khi nó hơi cũ thì trả luôn bản cũ, đồng thời cho **một** người đi tính lại ở phía sau.

👉 **1 câu** cùng lúc, và request chờ lâu nhất là **0 ms**.

```timeline
{
  "title": "Trả bản cũ trước, sửa sau",
  "lanes": ["Người dùng", "Cache", "Người tính lại"],
  "steps": [
    {"lane": 1, "kind": "info", "text": "bản này đã quá 1 giây"},
    {"lane": 0, "kind": "ok", "text": "nhận bản cũ, 0 ms"},
    {"lane": 2, "kind": "read", "text": "đi tính lại, một mình"},
    {"lane": 0, "kind": "ok", "text": "người khác cũng nhận bản cũ, 0 ms"},
    {"lane": 2, "kind": "write", "text": "ghi bản mới"}
  ],
  "end": {"ok": true, "text": "Không ai phải chờ. Đổi lại là số liệu cũ thêm 0,3 giây"}
}
```

HTTP có sẵn đúng ý này: `Cache-Control: max-age=1, stale-while-revalidate=30`.
