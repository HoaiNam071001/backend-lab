Hai người cùng nạp 10 đồng vào một tài khoản đang có 100. Cuối cùng phải là 120. Code thì đọc ra, cộng trong ứng dụng, rồi ghi lại:

```timeline
{
  "title": "Một lần cộng biến mất",
  "lanes": ["Transaction A", "Database", "Transaction B"],
  "mem": {"số dư": 100},
  "steps": [
    {"lane": 0, "kind": "read", "text": "đọc: 100"},
    {"lane": 2, "kind": "read", "text": "đọc: 100"},
    {"lane": 0, "kind": "write", "text": "ghi 110, COMMIT", "set": {"số dư": 110}},
    {"lane": 2, "kind": "write", "text": "ghi 110, COMMIT", "set": {"số dư": 110}, "note": "B tính từ con số 100 đã cũ, và đè lên kết quả của A."}
  ],
  "end": {"ok": false, "text": "Còn 110, mất 10 đồng của A"}
}
```

Cả hai đều nằm trong transaction đàng hoàng. Vậy `BEGIN ... COMMIT` chưa đủ. Còn phải hỏi: hai transaction chạy cùng lúc thì **được nhìn thấy gì của nhau**? Câu trả lời là **isolation level**.
