Có luật cảnh báo: **tỉ lệ lỗi trên 5% thì gọi người trực**. Đêm qua không ai bị gọi. Vậy đêm qua hệ thống khỏe?

Không có cảnh báo có thể nghĩa là hai điều **trái ngược** nhau: mọi thứ tốt, hoặc mọi thứ hỏng tới mức không còn ai để kêu.

```timeline
{
  "title": "Người canh cũng ngủ",
  "lanes": ["Dịch vụ", "Giám sát", "Người trực"],
  "mem": {"màn hình": "xanh"},
  "steps": [
    {"lane": 0, "kind": "ok", "text": "lỗi 0,2%"},
    {"lane": 0, "kind": "fail", "text": "tiến trình chết hẳn"},
    {"lane": 1, "kind": "read", "text": "tỉ lệ lỗi là...?", "note": "Không có request nào được ghi nhận, nên cũng không có lỗi nào."},
    {"lane": 1, "kind": "info", "text": "không có gì vượt 5%"},
    {"lane": 2, "kind": "ok", "text": "ngủ ngon"}
  ],
  "end": {"ok": false, "text": "Chết hẳn lại yên ắng hơn là lỗi vặt"}
}
```

Bài này thử ba kiểu hỏng: trả lỗi 40%, chết hẳn, và **chính hệ thống giám sát** chết.
