Có việc chỉ được **một người** làm tại một thời điểm, như chốt sổ cuối ngày. Nhưng bạn có nhiều server, `sync.Mutex` không với tới máy khác. Vậy để khóa ở Redis:

```
SET khoa:chot-so <ten-toi> NX PX 10000
```

`NX`: chỉ đặt được nếu chưa có. `PX 10000`: tự hết hạn sau 10 giây, phòng khi người giữ khóa chết.

Vấn đề là khóa hết hạn theo **đồng hồ của Redis**, còn người giữ khóa thì không hay biết:

```timeline
{
  "title": "Ngủ quên khi đang cầm chìa khóa",
  "lanes": ["Tiến trình A", "Redis", "Tiến trình B"],
  "mem": {"chủ khóa": "không ai", "dữ liệu": 0},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "lấy khóa, đọc: 0", "set": {"chủ khóa": "A"}},
    {"lane": 0, "kind": "wait", "text": "đứng hình 30 giây", "note": "GC dừng cả chương trình, máy ảo bị dời chỗ, ổ đĩa treo. A không biết là thời gian đã trôi."},
    {"lane": 1, "kind": "unlock", "text": "giây 10: khóa hết hạn", "set": {"chủ khóa": "không ai"}},
    {"lane": 2, "kind": "lock", "text": "lấy khóa", "set": {"chủ khóa": "B"}},
    {"lane": 2, "kind": "write", "text": "ghi 1", "set": {"dữ liệu": 1}},
    {"lane": 0, "kind": "write", "text": "tỉnh dậy, ghi 1", "set": {"dữ liệu": 1}, "note": "A tính từ số 0 nó đọc 30 giây trước."}
  ],
  "end": {"ok": false, "text": "Hai lần cộng, kết quả là 1"}
}
```

Bài này mô phỏng 1.000 lần: 20 lần A bị đứng hình, 20 lần A chết hẳn.
