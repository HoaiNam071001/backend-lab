Làm xong thì mở khóa: `DEL khoa:chot-so`. Một dòng, sai được chỗ nào?

```timeline
{
  "title": "Mở nhầm cửa nhà người khác",
  "lanes": ["A", "Redis", "B", "C"],
  "mem": {"chủ khóa": "A"},
  "steps": [
    {"lane": 0, "kind": "wait", "text": "làm lâu hơn 10 giây"},
    {"lane": 1, "kind": "unlock", "text": "khóa của A hết hạn", "set": {"chủ khóa": "không ai"}},
    {"lane": 2, "kind": "lock", "text": "B lấy khóa, bắt đầu làm", "set": {"chủ khóa": "B"}},
    {"lane": 0, "kind": "unlock", "text": "A xong: DEL", "set": {"chủ khóa": "không ai"}, "note": "A vừa xóa khóa của B."},
    {"lane": 3, "kind": "lock", "text": "C lấy khóa, cũng bắt đầu làm", "set": {"chủ khóa": "C"}}
  ],
  "end": {"ok": false, "text": "B và C cùng làm một lúc"}
}
```

Một lần chậm của A kéo theo cả dây: C xong lại xóa khóa của D, và cứ thế.

Bài này cho A làm từ 8 tới 12 giây, hạn khóa 10 giây.
