Bài trước chặn được file **hỏng**. Lần này file hoàn toàn hợp lệ: đúng định dạng, đúng kích thước. Chỉ là một luật mới viết hơi rộng tay, **chặn nhầm 30% khách thật**.

Không phép kiểm tra nào bắt được, vì muốn biết luật sai thì phải thấy nó chạy với khách thật.

```timeline
{
  "title": "Thử độc bằng cả làng",
  "lanes": ["Người sửa luật", "200 server", "Người trực"],
  "mem": {"server dính": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "bấm Áp dụng"},
    {"lane": 1, "kind": "write", "text": "cả 200 server nhận", "set": {"server dính": 200}},
    {"lane": 1, "kind": "fail", "text": "30% khách bị chặn"},
    {"lane": 2, "kind": "wait", "text": "20 phút: khách kêu, họp, tìm nguyên nhân"},
    {"lane": 2, "kind": "write", "text": "lùi lại", "set": {"server dính": 0}}
  ],
  "end": {"ok": false, "text": "Phát trong một giây, sửa mất 20 phút"}
}
```

**Canary** là con chim hoàng yến thợ mỏ mang theo xuống hầm: khí độc thì chim ngất trước. Ở đây là 1% server.
