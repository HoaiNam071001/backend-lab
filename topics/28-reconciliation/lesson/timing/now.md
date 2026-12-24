```sql
WHERE created_at < now()
```

👉 80 cảnh báo: 5 thật, **75 báo nhầm**. 75 cái đó là giao dịch của vài phút cuối, còn đang trên đường.

Hệ thống càng đông thì càng tệ. Thử **Giao dịch mỗi giờ** = 5.000: **658** báo nhầm, vẫn chỉ 5 cái thật.
