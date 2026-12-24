Thêm một dòng giữa hai pha: **ghi lại quyết định**.

```go
prepare(A); prepare(B)                       // pha 1
db.Exec(`INSERT INTO decisions VALUES ($1)`) // điểm không quay đầu
commitPrepared(A); commitPrepared(B)         // pha 2
```

Khi khôi phục thì đọc quyết định, không đoán:

- **Có** dòng quyết định: commit nốt.
- **Không có**: chưa bên nào commit, hủy là an toàn.

👉 6 lần chết để lại **9 transaction treo**. Khôi phục commit 3, hủy 6. **0 lần** chuyển nửa vời.

Cả giao dịch lớn được quyết định bởi **một** lần commit duy nhất, ở dòng `INSERT INTO decisions`. Mọi thứ khác chỉ là làm theo.
