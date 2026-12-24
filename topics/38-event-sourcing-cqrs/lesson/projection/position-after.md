Tách ra một tiến trình riêng gọi là **projector**. Nó đọc sự kiện theo thứ tự, và nhớ mình đã đọc tới đâu:

```go
e := nextEventAfter(position)
updateBalance(e)
// chết ở đây
savePosition(e.ID)
```

Chết thì bật lại đọc tiếp, không sót sự kiện nào. Nhưng:

👉 Bảng đọc **thừa 230**. 23 sự kiện được cộng **hai lần**.

Đổi thứ tự, lưu vị trí trước rồi cập nhật sau, thì lại thành thiếu. Hai bước rời nhau thì xếp kiểu nào cũng có khe hở.
