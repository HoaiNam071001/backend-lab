```go
db.Exec(`UPDATE wallets SET balance = balance - $1 WHERE id = $2`, amount, from)
// server chết ở đây thì sao?
db.Exec(`UPDATE wallets SET balance = balance + $1 WHERE id = $2`, amount, to)
```

👉 Mất **114.000 đồng** sau 400 lần chuyển:

- 10 lần server chết giữa hai câu: 100.000.
- 14 lần tính sai phí: 14.000.
