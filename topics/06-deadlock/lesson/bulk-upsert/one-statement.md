```sql
INSERT INTO views (page, n)
SELECT page, 1 FROM unnest($1::text[]) AS page ORDER BY page
ON CONFLICT (page) DO UPDATE SET n = views.n + 1;
```

**Ý tưởng:** gửi cả batch trong **một** câu lệnh, đã sắp xếp. Khóa chỉ bị giữ trong vài ms thay vì suốt 100 lượt đi về.

Lần đo mẫu: khoảng **12 ms**, nhanh hơn bản sắp xếp từng câu khoảng 4 lần.

| Ưu | Nhược |
|---|---|
| Nhanh nhất, giữ khóa ngắn nhất | Một key không được xuất hiện hai lần trong cùng batch |

**Một câu lệnh vẫn có thể deadlock** nếu không sắp xếp: bên trong, Postgres vẫn khóa từng dòng một theo thứ tự dữ liệu đưa vào.

**Đây là cách nên dùng cho ghi hàng loạt.**
