Job đối soát đã chạy đúng. Nhưng sáng nào cũng có vài chục cảnh báo, mở ra thì giao dịch nào cũng ổn. Tới tuần thứ hai không ai mở nữa. Tuần thứ ba có một cảnh báo thật.

Hai lý do hay gặp nhất:

```timeline
{
  "title": "Bên kia ghi trễ vài phút",
  "lanes": ["Hệ thống của mình", "Cổng thanh toán", "Job đối soát"],
  "steps": [
    {"lane": 0, "kind": "write", "text": "23:55 ghi giao dịch"},
    {"lane": 2, "kind": "read", "text": "00:00 đọc sổ của mình: có"},
    {"lane": 2, "kind": "read", "text": "00:00 đọc sổ bên kia: không có"},
    {"lane": 2, "kind": "fail", "text": "BÁO ĐỘNG: mất giao dịch"},
    {"lane": 1, "kind": "write", "text": "00:07 ghi giao dịch", "note": "Có mất gì đâu, chỉ tới chậm."}
  ],
  "end": {"ok": false, "text": "Báo nhầm"}
}
```

Lý do thứ hai: **"ngày" của hai bên không giống nhau**. Mình cắt ngày theo giờ Việt Nam, bên kia theo giờ UTC, lệch 7 tiếng.

Bài này mô phỏng hai ngày giao dịch, 600 cái mỗi giờ. Bên kia ghi trễ từ 0 tới 15 phút. Chỉ có **5 giao dịch mất thật**.
