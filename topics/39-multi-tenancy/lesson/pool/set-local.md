```sql
BEGIN;
SET LOCAL ROLE app;
SELECT set_config('app.tenant', '10', true);   -- true: chỉ trong transaction này
SELECT * FROM orders;
COMMIT;                                         -- tự xóa sạch
```

Và luật RLS phải coi "chưa khai báo" là **không khớp dòng nào**:

```sql
USING (tenant_id = NULLIF(current_setting('app.tenant', true), '')::int)
```

👉 30 request quên khai báo nhận **danh sách rỗng**. Lộ **0**.

Danh sách rỗng cũng là lỗi, nhưng là lỗi tốt: khách gọi báo "sao không thấy đơn nào" trong 5 phút, thay vì một vụ lộ dữ liệu mà ba tháng sau mới biết.
