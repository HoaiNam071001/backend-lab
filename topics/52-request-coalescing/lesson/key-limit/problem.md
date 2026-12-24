Vẫn kênh nóng đó, nhưng lần này mọi người **cuộn đọc lịch sử**. Mỗi người ở một trang khác nhau, nên mỗi query là một câu khác. Không có gì trùng để gộp.

```timeline
{
  "title": "Khác câu hỏi, cùng chỗ nóng",
  "lanes": ["1.000 người ở kênh nóng", "singleflight", "Database", "Kênh khác"],
  "steps": [
    {"lane": 0, "kind": "send", "text": "trang 1, trang 2, trang 3..."},
    {"lane": 1, "kind": "info", "text": "key nào cũng khác, không gộp được"},
    {"lane": 2, "kind": "wait", "text": "1.000 query mỗi giây, sức chỉ 500"},
    {"lane": 3, "kind": "fail", "text": "lại bị vạ lây"}
  ],
  "end": {"ok": false, "text": "Không giảm được số việc, thì phải giới hạn ai được chiếm bao nhiêu"}
}
```

Không thể phục vụ hết mọi người ở kênh nóng: việc vượt quá sức database. Câu hỏi còn lại là **ai chịu thiệt**: cả hệ thống, hay chỉ kênh đó?
