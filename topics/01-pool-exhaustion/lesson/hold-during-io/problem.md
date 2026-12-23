Mở một kết nối tới Postgres khá đắt, nên app giữ sẵn vài kết nối trong một **connection pool**. Request nào cần DB thì **mượn** một connection, xong thì **trả**.

Hãy hình dung quán cà phê có 5 cái bàn. Khách uống xong đứng dậy ngay thì 5 bàn phục vụ được rất nhiều người. Nhưng nếu ai cũng ngồi giữ bàn để đợi một cuộc điện thoại, khách mới phải đứng ngoài cửa, dù quầy pha chế đang rảnh.

Code hay gặp: mở transaction, đọc user, gọi API thanh toán, rồi mới ghi đơn hàng.

```timeline
{
  "title": "Pool có 1 connection, hai request",
  "lanes": ["Request 1", "Request 2"],
  "mem": {"connection rảnh": 1, "đồng hồ": "0 ms"},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "BEGIN (mượn conn)", "set": {"connection rảnh": 0}, "note": "Request 1 mượn connection duy nhất."},
    {"lane": 0, "kind": "read", "text": "SELECT user, 1 ms", "set": {"đồng hồ": "1 ms"}},
    {"lane": 1, "kind": "wait", "text": "mượn conn … chờ", "note": "Hết connection. Request 2 đứng chờ, chưa gửi được câu SQL nào."},
    {"lane": 0, "kind": "info", "text": "gọi API 100 ms", "set": {"đồng hồ": "101 ms"}, "note": "Request 1 không dùng DB nhưng vẫn giữ connection. DB hoàn toàn rảnh."},
    {"lane": 0, "kind": "unlock", "text": "INSERT, COMMIT", "set": {"connection rảnh": 1, "đồng hồ": "102 ms"}},
    {"lane": 1, "kind": "lock", "text": "được conn", "set": {"connection rảnh": 0}, "note": "Request 2 chờ hơn 100 ms chỉ để bắt đầu."}
  ],
  "end": {"ok": false, "text": "Request càng nhiều, người đến sau chờ càng lâu, tới lúc hết timeout"}
}
```

**Triệu chứng ở production:** mọi API cùng chậm hoặc báo `context deadline exceeded`, kể cả API đơn giản. Mở dashboard DB thì thấy CPU thấp, không có query chậm. Nhiều người kết luận nhầm là "DB có vấn đề", trong khi app đang tự kẹt.
