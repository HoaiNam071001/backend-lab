Tạo một role thường, không sở hữu bảng, và cho ứng dụng dùng role đó:

```sql
CREATE ROLE app NOLOGIN;
GRANT SELECT ON orders TO app;

SET LOCAL ROLE app;       -- hoặc cho app đăng nhập thẳng bằng role này
```

👉 Câu quên `WHERE` giờ trả về **50 dòng**, đều của mình. Lộ **0 dòng**.

```timeline
{
  "title": "Database tự đóng cửa",
  "lanes": ["Ứng dụng", "Database"],
  "steps": [
    {"lane": 0, "kind": "info", "text": "app.tenant = 1, role app"},
    {"lane": 0, "kind": "read", "text": "SELECT * FROM orders", "note": "Vẫn là câu query quên lọc."},
    {"lane": 1, "kind": "info", "text": "luật: thêm tenant_id = 1"},
    {"lane": 1, "kind": "ok", "text": "50 dòng của khách 1"}
  ],
  "end": {"ok": true, "text": "Lập trình viên quên, database vẫn nhớ"}
}
```
