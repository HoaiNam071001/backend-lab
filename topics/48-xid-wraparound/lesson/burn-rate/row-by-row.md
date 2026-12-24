```go
for _, m := range messages {
    db.Exec(`INSERT INTO messages ...`, m)   // mỗi câu tự là một transaction
}
```

👉 3.000 dòng, **3.000 số**. Với 1.000 dòng mỗi giây thì **24 ngày** là hết nửa vòng.

24 ngày nghĩa là autovacuum phải freeze xong **mọi bảng**, kể cả bảng 2 TB, trong thời gian đó, liên tục, mãi mãi.
