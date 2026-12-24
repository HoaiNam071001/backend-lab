```go
row := db.QueryRow("SELECT response FROM seen_keys WHERE key = $1", key)
if found { return row.response }          // thấy rồi thì thôi
resp := charge(amount)
db.Exec("INSERT INTO seen_keys VALUES ($1, $2)", key, resp)
```

👉 Có kiểm tra key đàng hoàng, mà vẫn trừ tiền **5 lần**.

```timeline
{
  "title": "Cả hai cùng thấy chưa có",
  "lanes": ["Request 1", "Request 2"],
  "mem": {"bảng key": "trống", "đã trừ": 0},
  "steps": [
    {"lane": 0, "kind": "read", "text": "key có chưa? → chưa"},
    {"lane": 1, "kind": "read", "text": "key có chưa? → chưa", "note": "Request 1 chưa kịp ghi key."},
    {"lane": 0, "kind": "write", "text": "trừ tiền", "set": {"đã trừ": 1}},
    {"lane": 1, "kind": "write", "text": "trừ tiền", "set": {"đã trừ": 2}},
    {"lane": 0, "kind": "write", "text": "ghi key", "set": {"bảng key": "có"}},
    {"lane": 1, "kind": "write", "text": "ghi key"}
  ],
  "end": {"ok": false, "text": "Kiểm tra rồi mới làm: lại là race condition"}
}
```

Nguy hiểm ở chỗ nó **chạy đúng khi thử bằng tay**: bấm hai lần cách nhau một giây thì lần sau thấy key. Chỉ sai khi hai request tới sát nhau, mà đó lại đúng là tình huống hay xảy ra nhất.
