```go
if keyExists { return oldResponse }       // không nhìn nội dung
```

👉 Bấm **Chạy** rồi mở nhật ký:

```
Trả 500 → 200 OK, đã trả 10, mã #1
```

Câu trả lời ghi rõ "đã trả 10" cho một yêu cầu 500. Hầu hết client chỉ nhìn mã `200` và đi tiếp.
