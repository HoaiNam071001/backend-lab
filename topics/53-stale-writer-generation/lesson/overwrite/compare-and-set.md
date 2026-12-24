```go
tag, _ := db.Exec(`UPDATE active SET generation = $1
                   WHERE id = 1 AND generation < $1`, myPlan)
if tag.RowsAffected() == 0 {
    return errStale                   // đã có bản mới hơn, bỏ
}
```

**Ý tưởng:** đưa phép kiểm tra **vào trong** câu ghi. Database làm cả hai trong một bước, không còn khoảng hở nào để khựng vào.

```timeline
{
  "title": "Kiểm tra ngay lúc ghi",
  "lanes": ["Worker A (chậm)", "Worker B"],
  "mem": {"DNS đang dùng": "bản 1"},
  "steps": [
    {"lane": 0, "kind": "wait", "text": "khựng …"},
    {"lane": 1, "kind": "write", "text": "ghi 5 nếu đang < 5", "set": {"DNS đang dùng": "bản 5"}},
    {"lane": 0, "kind": "info", "text": "tỉnh dậy"},
    {"lane": 0, "kind": "fail", "text": "ghi 2 nếu đang < 2", "note": "Đang là 5, điều kiện sai, 0 dòng được sửa."}
  ],
  "end": {"ok": true, "text": "Ngủ bao lâu cũng không gây hại"}
}
```

👉 Cuối cùng là **bản 5**. Lần ghi cũ bị từ chối, worker B không phải chờ ai.

Con số tăng dần này gọi là **generation number** (cũng gọi là epoch, term, fencing token). Nó cho phép nơi nhận **tự** nhận ra người gửi đã lỗi thời.

So với cột `version` ở chủ đề 13: ở đó so **bằng** (`version = 7`, ai chen vào là làm lại). Ở đây so **nhỏ hơn**, vì bản 5 được phép nhảy qua 2, 3, 4.
