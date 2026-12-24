Muốn nối chuỗi thì phải biết **hash của dòng cuối**. Đọc dòng cuối, tính, ghi dòng mới. Đọc rồi ghi... nghe quen không? (Chủ đề 12.)

```timeline
{
  "title": "Hai mắt xích móc vào một chỗ",
  "lanes": ["Request A", "Chuỗi", "Request B"],
  "mem": {"cuối chuỗi": "h7"},
  "steps": [
    {"lane": 0, "kind": "read", "text": "dòng cuối là h7"},
    {"lane": 2, "kind": "read", "text": "dòng cuối là h7"},
    {"lane": 0, "kind": "write", "text": "h8 = hash(h7, A)", "set": {"cuối chuỗi": "h8"}},
    {"lane": 2, "kind": "write", "text": "h8' = hash(h7, B)", "set": {"cuối chuỗi": "h8 hay h8' ?"}},
    {"lane": 1, "kind": "fail", "text": "h7 có hai dòng nối tiếp"}
  ],
  "end": {"ok": false, "text": "Chuỗi rẽ nhánh: bị phá, hay chỉ là hai người ghi cùng lúc?"}
}
```

Rẽ nhánh thì mất luôn ý nghĩa: kiểm tra lúc nào cũng báo hỏng, và người ta sẽ **tắt cảnh báo**.
