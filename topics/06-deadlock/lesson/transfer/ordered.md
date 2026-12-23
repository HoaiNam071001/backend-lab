```go
first, second := from, to
if first > second {
    first, second = second, first
}
// luôn khóa id nhỏ trước, dù ai gửi cho ai
```

```timeline
{
  "title": "Cả hai cùng khóa An (id 1) trước",
  "lanes": ["Giao dịch 1: An → Bình", "Giao dịch 2: Bình → An"],
  "mem": {"khóa dòng An": "trống", "khóa dòng Bình": "trống"},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "trừ tiền An", "set": {"khóa dòng An": "GD 1"}},
    {"lane": 1, "kind": "wait", "text": "cộng tiền An … chờ", "note": "Giao dịch 2 cũng bắt đầu từ An, nên chờ ngay từ đầu. Nó chưa giữ khóa nào."},
    {"lane": 0, "kind": "lock", "text": "cộng tiền Bình", "set": {"khóa dòng Bình": "GD 1"}, "note": "Không ai cản."},
    {"lane": 0, "kind": "unlock", "text": "COMMIT", "set": {"khóa dòng An": "trống", "khóa dòng Bình": "trống"}},
    {"lane": 1, "kind": "lock", "text": "cộng tiền An", "set": {"khóa dòng An": "GD 2"}},
    {"lane": 1, "kind": "write", "text": "trừ tiền Bình, COMMIT", "set": {"khóa dòng An": "trống"}}
  ],
  "end": {"ok": true, "text": "Vẫn phải chờ nhau một chút, nhưng không bao giờ thành vòng tròn"}
}
```

**Ý tưởng:** nếu ai cũng khóa theo **cùng một thứ tự**, người đến sau sẽ chờ ở cửa đầu tiên khi tay chưa cầm gì. Không thể có vòng tròn.

| Ưu | Nhược |
|---|---|
| Hết hẳn deadlock, không cần chạy lại | Phải biết trước cần khóa những dòng nào |
| Chỉ vài dòng code | Mọi chỗ trong hệ thống phải theo cùng quy ước |

Cách viết khác, khóa hết ngay từ đầu bằng một câu:

```sql
SELECT id FROM accounts WHERE id = ANY($1) ORDER BY id FOR UPDATE;
```

Đừng quên `ORDER BY`. Thiếu nó thì thứ tự khóa do Postgres tự chọn.

**Đây là cách nên dùng mặc định.**
