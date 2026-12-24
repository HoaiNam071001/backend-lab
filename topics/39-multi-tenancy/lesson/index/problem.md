Màn hình nào cũng có câu này:

```sql
SELECT * FROM orders WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT 20;
```

Có index trên `created_at` rồi. Khách lớn nhất, 300.000 đơn, thấy rất nhanh. Rồi một khách **nhỏ xíu**, 10 đơn từ năm ngoái, kêu chậm.

```timeline
{
  "title": "Lật từ mới về cũ để tìm khách nhỏ",
  "lanes": ["Khách lớn", "Index theo thời gian", "Khách nhỏ"],
  "steps": [
    {"lane": 0, "kind": "read", "text": "20 đơn mới nhất của tôi"},
    {"lane": 1, "kind": "ok", "text": "20 dòng đầu đều là khách lớn: xong"},
    {"lane": 2, "kind": "read", "text": "20 đơn mới nhất của tôi"},
    {"lane": 1, "kind": "read", "text": "dòng 1: khách lớn, bỏ"},
    {"lane": 1, "kind": "read", "text": "dòng 2: khách lớn, bỏ"},
    {"lane": 1, "kind": "wait", "text": "... 299.990 dòng nữa"},
    {"lane": 2, "kind": "ok", "text": "cuối cùng cũng thấy 10 đơn"}
  ],
  "end": {"ok": false, "text": "Khách ít dữ liệu nhất lại chờ lâu nhất"}
}
```

Như tìm thư của mình trong thùng thư chung của cả tòa nhà: nhà nhận nhiều thư thì thò tay vào là có, nhà cả năm một lá thì phải lục tới đáy.
