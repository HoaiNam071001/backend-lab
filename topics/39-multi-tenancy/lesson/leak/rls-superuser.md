Postgres có **row-level security** (RLS): đặt luật ngay trên bảng, database tự thêm điều kiện vào **mọi** query.

```sql
ALTER TABLE orders ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_only ON orders
  USING (tenant_id = current_setting('app.tenant')::int);

SELECT set_config('app.tenant', '1', true);   -- đang phục vụ khách 1
SELECT * FROM orders;                          -- quên WHERE cũng không sao?
```

👉 Vẫn lộ **950 dòng**. Y như chưa làm gì.

Lý do: ứng dụng đang kết nối bằng **superuser**. Superuser bỏ qua mọi luật RLS, không cảnh báo một lời. **Chủ sở hữu bảng** cũng vậy, mà app dùng luôn tài khoản chạy migration thì chính là chủ sở hữu.

Đây là chỗ nhiều nhóm tưởng đã an toàn.
