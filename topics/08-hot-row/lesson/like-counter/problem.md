Một bài viết bỗng viral. Mỗi lượt like chạy một transaction: ghi vào bảng `likes`, cộng 1 vào bộ đếm, ghi thông báo, commit.

```sql
UPDATE counters SET n = n + 1 WHERE post_id = 1;
```

Câu này đúng, không mất like nào (chủ đề 12, 13). Vấn đề là **tốc độ**. `UPDATE` khóa dòng tới tận lúc commit, nên mọi người bấm like phải xếp thành **một hàng**.

```timeline
{
  "title": "Ba người like cùng một bài",
  "lanes": ["An", "Bình", "Chi"],
  "mem": {"khóa bộ đếm": "trống", "like": 0},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "UPDATE n + 1", "set": {"khóa bộ đếm": "An"}},
    {"lane": 1, "kind": "wait", "text": "UPDATE … chờ An"},
    {"lane": 2, "kind": "wait", "text": "UPDATE … chờ Bình", "note": "Chi phải chờ cả hai người phía trước."},
    {"lane": 0, "kind": "write", "text": "ghi thông báo, COMMIT", "set": {"khóa bộ đếm": "Bình", "like": 1}},
    {"lane": 1, "kind": "write", "text": "ghi thông báo, COMMIT", "set": {"khóa bộ đếm": "Chi", "like": 2}},
    {"lane": 2, "kind": "write", "text": "ghi thông báo, COMMIT", "set": {"khóa bộ đếm": "trống", "like": 3}}
  ],
  "end": {"ok": false, "text": "Đếm đúng, nhưng thêm server cũng không nhanh hơn"}
}
```

Dòng bị nhiều người tranh như vậy gọi là **hot row**. Transaction giữ khóa 5 ms thì trần là 200 like mỗi giây, dù DB có bao nhiêu nhân CPU.

Giống siêu thị có 20 quầy thu ngân nhưng cả 20 dùng chung một cây bút.
