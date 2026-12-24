Giới hạn **100 request mỗi giây**. Cách đếm đơn giản nhất: mỗi giây tròn là một ô, hết giây thì về 0.

```timeline
{
  "title": "Canh đúng lúc đồng hồ nhảy",
  "lanes": ["Khách", "Bộ đếm"],
  "mem": {"đếm": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "giây 0,95: gửi 100 cái"},
    {"lane": 1, "kind": "ok", "text": "cho qua hết", "set": {"đếm": 100}},
    {"lane": 1, "kind": "info", "text": "giây 1,00: ô mới, về 0", "set": {"đếm": 0}},
    {"lane": 0, "kind": "send", "text": "giây 1,05: gửi 100 cái"},
    {"lane": 1, "kind": "ok", "text": "cho qua hết", "set": {"đếm": 100}}
  ],
  "end": {"ok": false, "text": "200 request trong 0,1 giây, và bộ đếm nói là đúng luật"}
}
```
