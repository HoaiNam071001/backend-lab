### Cần nhớ

- Ứng dụng **không** đăng nhập bằng superuser hay chủ sở hữu bảng. Tài khoản chạy migration và tài khoản của app là hai tài khoản khác nhau.
- Muốn chủ sở hữu cũng phải theo luật: `ALTER TABLE orders FORCE ROW LEVEL SECURITY`. Superuser thì không có cách nào ép.
- Vẫn nên viết `WHERE tenant_id`. RLS là lớp bảo vệ thứ hai.
- RLS chống **quên**, không chống được SQL injection: kẻ chạy được SQL tùy ý thì cũng tự đổi được `app.tenant`.

### Kiểm tra trong 10 giây

```sql
SELECT current_user, rolsuper, rolbypassrls FROM pg_roles WHERE rolname = current_user;
SELECT relname, relrowsecurity, relforcerowsecurity FROM pg_class WHERE relname = 'orders';
```

### Ba cách tách khách hàng

| | Chung bảng + `tenant_id` | Mỗi khách một schema | Mỗi khách một database |
|---|---|---|---|
| Số khách hợp lý | Hàng chục nghìn trở lên | Vài trăm | Vài chục |
| Migration | Chạy một lần | Chạy cho từng schema | Chạy cho từng database |
| Khôi phục riêng một khách | Khó | Vừa | Dễ |
| Khách này làm chậm khách kia | Có | Có | Không, nếu khác máy |
| Rủi ro lộ dữ liệu | Cao nhất, cần RLS | Thấp hơn | Thấp nhất |

Bắt đầu bằng cột đầu tiên. Khách lớn đòi tách riêng thì chuyển họ sang database riêng, còn lại giữ nguyên.

### Câu hỏi phỏng vấn hay gặp

- Đã bật RLS mà vẫn lộ dữ liệu, bạn kiểm tra gì đầu tiên?
- Chọn giữa chung bảng, tách schema và tách database thế nào?
