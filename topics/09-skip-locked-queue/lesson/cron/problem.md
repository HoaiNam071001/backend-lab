Service có cron 8 giờ sáng gửi báo cáo cho khách. Lúc đầu chạy một instance, mọi thứ tốt. Rồi bạn tăng lên 3 instance để chịu tải, và khách nhận **3 email**.

Mỗi instance đều có đồng hồ riêng, đều thấy 8 giờ, đều gửi. Cần cách để chúng thống nhất **ai làm**.

Postgres có **advisory lock**: khóa theo một con số do bạn tự chọn, không gắn với dòng hay bảng nào. Giống treo biển "đang có người" lên cửa: Postgres giữ biển, còn ý nghĩa của nó do các bạn tự quy ước.

```sql
SELECT pg_try_advisory_xact_lock(9001);   -- true: lấy được; false: người khác đang giữ
```
