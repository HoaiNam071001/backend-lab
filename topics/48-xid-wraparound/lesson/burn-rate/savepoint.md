Gom vào một transaction. Nhưng muốn một dòng lỗi không làm hỏng cả lô, nên bọc mỗi dòng trong một savepoint:

```sql
BEGIN;
SAVEPOINT s; INSERT ...; RELEASE s;
SAVEPOINT s; INSERT ...; RELEASE s;
...
COMMIT;
```

👉 **3.001 số**. Không tiết kiệm được gì!

Savepoint có ghi là một transaction con, và transaction con cũng được phát số riêng. Nhìn vào thì chỉ có **một** `COMMIT`, nên rất khó đoán ra.

Nhiều ORM tự tạo savepoint khi bạn lồng transaction. Trong pgx, gọi `tx.Begin()` chính là savepoint. Khối `BEGIN ... EXCEPTION` trong PL/pgSQL cũng vậy.
