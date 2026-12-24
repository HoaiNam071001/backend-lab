Mỗi lần cấp khóa, phát kèm một **số thứ tự** tăng dần. Khi ghi thì gửi kèm số đó. Nơi lưu dữ liệu nhớ số lớn nhất từng thấy, và **từ chối số nhỏ hơn**:

```sql
UPDATE so_cai SET gia_tri = $1, so_khoa = $2
WHERE id = 1 AND so_khoa <= $2;      -- sửa 0 dòng: tôi là người cũ
```

👉 **0** lần mất dữ liệu, **20** lần ghi muộn bị từ chối. A biết mình đã lỡ, và làm lại từ đầu.

```timeline
{
  "title": "Chìa khóa có đánh số",
  "lanes": ["Tiến trình A (số 1)", "Nơi lưu dữ liệu", "Tiến trình B (số 2)"],
  "mem": {"số lớn nhất": 0},
  "steps": [
    {"lane": 0, "kind": "wait", "text": "đứng hình"},
    {"lane": 2, "kind": "write", "text": "ghi, kèm số 2", "set": {"số lớn nhất": 2}},
    {"lane": 0, "kind": "write", "text": "tỉnh dậy, ghi, kèm số 1"},
    {"lane": 1, "kind": "fail", "text": "1 nhỏ hơn 2: từ chối"}
  ],
  "end": {"ok": true, "text": "Người cũ không phá được việc của người mới"}
}
```

Số này gọi là **fencing token**. Mấu chốt: người bảo vệ dữ liệu là **nơi lưu**, không phải cái khóa.
