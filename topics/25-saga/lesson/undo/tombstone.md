Lệnh hoàn tới mà chưa thấy lệnh trừ thì **đừng bỏ qua**. Ghi lại một dấu: "đơn này đã hủy".

```sql
-- hoàn, mà chưa từng trừ:
INSERT INTO payments VALUES ($1, 'cancelled') ON CONFLICT DO NOTHING

-- trừ:
INSERT INTO payments VALUES ($1, 'charged') ON CONFLICT DO NOTHING
-- thêm được 1 dòng thì mới trừ tiền
```

👉 **0 khách** bị sai, cả ba nhóm.

```timeline
{
  "title": "Lệnh trừ tới muộn vấp phải dấu đã hủy",
  "lanes": ["Mạng", "Ví"],
  "mem": {"ví khách": 100, "đơn 7": "chưa có"},
  "steps": [
    {"lane": 0, "kind": "send", "text": "hoàn đơn 7"},
    {"lane": 1, "kind": "write", "text": "ghi dấu đã hủy", "set": {"đơn 7": "cancelled"}},
    {"lane": 0, "kind": "send", "text": "trừ đơn 7 (tới muộn)"},
    {"lane": 1, "kind": "read", "text": "đơn 7 đã có dòng rồi"},
    {"lane": 1, "kind": "ok", "text": "không trừ"}
  ],
  "end": {"ok": true, "text": "Ví còn nguyên 100"}
}
```

Dấu này hay được gọi là **tombstone** (bia mộ): thứ để lại báo rằng "cái này đã chết, đừng làm nó sống lại".
