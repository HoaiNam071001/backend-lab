```go
dbA.Exec(`UPDATE accounts SET balance = balance - 100 ...`)
// chết ở đây
dbB.Exec(`UPDATE accounts SET balance = balance + 100 ...`)
```

👉 60 lần chuyển, chết 6 lần: **6 lần chuyển nửa vời**, 600 đồng biến mất.

Chết bao nhiêu lần thì hỏng bấy nhiêu lần. Và không có gì trong hai database cho biết đơn nào hỏng.
