Bạn có một **biến đếm dùng chung**, ví dụ số lượt xem một bài viết. 100 request đến cùng lúc, mỗi request chạy trên một goroutine và cộng 1 vào biến đếm.

Trong Go, cộng 1 chỉ là một dòng:

```go
c++
```

Nhưng CPU làm **ba bước**: đọc `c` từ bộ nhớ, cộng 1, rồi ghi lại. Hai goroutine có thể chen vào giữa ba bước đó. Bấm ▶ để xem từng nhịp:

```timeline
{
  "title": "Hai goroutine cùng cộng 1, không có khóa",
  "lanes": ["Goroutine A", "Goroutine B"],
  "mem": {"c": 5},
  "steps": [
    {"lane": 0, "kind": "read", "text": "đọc c → 5", "note": "A đọc giá trị hiện tại: 5."},
    {"lane": 1, "kind": "read", "text": "đọc c → 5", "note": "B chen vào đọc trước khi A kịp ghi. B cũng thấy 5."},
    {"lane": 0, "kind": "write", "text": "ghi c = 5+1", "set": {"c": 6}, "note": "A ghi 6. Đến đây vẫn đúng."},
    {"lane": 1, "kind": "write", "text": "ghi c = 5+1", "set": {"c": 6}, "note": "B ghi 6 dựa trên số 5 đã cũ, đè mất phần cộng của A."}
  ],
  "end": {"ok": false, "text": "c = 6, đáng lẽ phải là 7: mất một lần cộng"}
}
```

Lỗi này gọi là **race condition**: kết quả phụ thuộc vào thứ tự may rủi giữa các goroutine.

**Vì sao nguy hiểm ở production:** không panic, không có log lỗi, chạy thử ở máy mình thường vẫn đúng. Lỗi chỉ lộ ra khi tải cao: bán quá số vé, đếm sai quota, cộng sai số dư.
