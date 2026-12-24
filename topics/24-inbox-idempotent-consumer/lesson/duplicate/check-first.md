```go
if exists(`SELECT 1 FROM seen WHERE id = $1`) { return }
credit()
insert(`INSERT INTO seen VALUES ($1)`)
```

👉 Còn thừa **30 lần**: đúng nhóm trùng cùng một lúc.

Hai consumer cùng hỏi "đã xử lý chưa", cùng nhận câu trả lời "chưa". Kiểm tra rồi mới làm, thì giữa kiểm tra và làm luôn có khe hở.
