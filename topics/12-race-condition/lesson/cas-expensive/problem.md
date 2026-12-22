CAS ở bài cơ bản nghe rất hay: không khóa, không ai phải ngủ chờ. Nhưng CAS có một giả định ngầm: **bị chen thì làm lại, và làm lại thì rẻ**.

Nếu mỗi lần cập nhật phải **tính toán tốn kém** từ giá trị cũ (tính lại bảng xếp hạng, gộp thống kê, mã hóa, nén...), thì mỗi lần bị chen là bỏ đi một phép tính tốn kém.

```timeline
{
  "title": "4 goroutine, mỗi lần tính mất 20 µs",
  "lanes": ["G1", "G2", "G3", "G4"],
  "mem": {"giá trị": 0, "lần tính": 0},
  "steps": [
    {"lane": 0, "kind": "info", "text": "đọc 0, tính 20 µs", "set": {"lần tính": 1}},
    {"lane": 1, "kind": "info", "text": "đọc 0, tính 20 µs", "set": {"lần tính": 2}},
    {"lane": 2, "kind": "info", "text": "đọc 0, tính 20 µs", "set": {"lần tính": 3}},
    {"lane": 3, "kind": "info", "text": "đọc 0, tính 20 µs", "set": {"lần tính": 4}, "note": "Cả 4 cùng tính song song trên 4 nhân CPU."},
    {"lane": 0, "kind": "ok", "text": "CAS ✓", "set": {"giá trị": 1}, "note": "Chỉ một người thắng."},
    {"lane": 1, "kind": "fail", "text": "CAS ✗ bỏ kết quả"},
    {"lane": 2, "kind": "fail", "text": "CAS ✗ bỏ kết quả"},
    {"lane": 3, "kind": "fail", "text": "CAS ✗ bỏ kết quả", "note": "3 phép tính 20 µs vừa đốt CPU vô ích. Ba người này phải tính lại từ đầu."}
  ],
  "end": {"ok": false, "text": "4 lần tính chỉ ra 1 lần cập nhật: 75% CPU bị đốt bỏ"}
}
```
