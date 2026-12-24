Chia bảng xong, xóa dữ liệu cũ rất nhanh. Còn query thì sao? Một bảng thành 12 bảng, nghĩa là 12 index riêng.

Nếu `WHERE` có khoảng thời gian, Postgres biết chỉ cần mở đúng một partition. Việc bỏ qua các partition không liên quan gọi là **partition pruning**. Không có thì phải tìm trong cả 12.

```timeline
{
  "title": "Tìm log của user 42",
  "lanes": ["Có khoảng thời gian", "Không có"],
  "mem": {"đã mở (có)": 0, "đã mở (không)": 0},
  "steps": [
    {"lane": 0, "kind": "info", "text": "cần tháng 6 → chỉ logs_2025_06"},
    {"lane": 1, "kind": "info", "text": "không biết tháng nào"},
    {"lane": 0, "kind": "read", "text": "tìm trong 1 index", "set": {"đã mở (có)": 1}},
    {"lane": 1, "kind": "read", "text": "tháng 1, tháng 2, tháng 3 …", "set": {"đã mở (không)": 3}},
    {"lane": 0, "kind": "ok", "text": "xong"},
    {"lane": 1, "kind": "read", "text": "… tới tháng 12", "set": {"đã mở (không)": 12}}
  ],
  "end": {"ok": true, "text": "Tủ hồ sơ chia ngăn theo tháng chỉ nhanh khi bạn biết tháng"}
}
```
