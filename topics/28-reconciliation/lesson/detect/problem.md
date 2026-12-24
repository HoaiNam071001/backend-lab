Mỗi đêm, bạn so sổ của mình với báo cáo của cổng thanh toán. Việc này gọi là **đối soát** (reconciliation). Nó là lưới an toàn cuối cùng: mọi lỗi mất message, ghi trùng, tính sai đều phải lòi ra ở đây.

Cách nhanh nhất là so tổng:

```timeline
{
  "title": "Hai lỗi che nhau",
  "lanes": ["Sổ của mình", "Cổng thanh toán"],
  "mem": {"tổng của mình": 0, "tổng bên kia": 0},
  "steps": [
    {"lane": 0, "kind": "write", "text": "đơn 1: 10.000", "set": {"tổng của mình": 10000}},
    {"lane": 1, "kind": "fail", "text": "không có đơn 1", "note": "Khách chưa trả tiền mà mình ghi là đã trả."},
    {"lane": 0, "kind": "fail", "text": "không có đơn 2", "note": "Khách trả tiền rồi mà mình không biết."},
    {"lane": 1, "kind": "write", "text": "đơn 2: 10.000", "set": {"tổng bên kia": 10000}},
    {"lane": 0, "kind": "read", "text": "1 đơn, tổng 10.000"},
    {"lane": 1, "kind": "read", "text": "1 đơn, tổng 10.000"}
  ],
  "end": {"ok": false, "text": "Tổng khớp, số đơn khớp, và cả hai đơn đều sai"}
}
```

Bài này có 100.000 giao dịch ở mỗi bên, với 12 sai lệch thuộc ba loại:

- 4 giao dịch **chỉ mình có**
- 4 giao dịch **chỉ bên kia có**
- 4 giao dịch hai bên có nhưng **lệch số tiền**
