Dòng đã cũ tới mức **ai cũng thấy** thì không cần nhớ số nữa. Đánh dấu nó là "đóng băng": luôn luôn ở quá khứ, khỏi so sánh.

👉 Ghi 50.000 dòng, còn đủ **50.000**. Không lần ghi nào bị từ chối. Thử 200.000 transaction, số quay hết ba vòng, vẫn đủ.

```timeline
{
  "title": "Đóng băng trước khi quá muộn",
  "lanes": ["VACUUM", "Dòng ghi lúc số 100", "Transaction hiện tại"],
  "steps": [
    {"lane": 0, "kind": "read", "text": "dòng này cũ hơn mọi transaction đang chạy"},
    {"lane": 0, "kind": "write", "text": "đánh dấu frozen"},
    {"lane": 1, "kind": "ok", "text": "không còn phụ thuộc vào số 100"},
    {"lane": 2, "kind": "ok", "text": "số bao nhiêu cũng thấy"}
  ],
  "end": {"ok": true, "text": "Số 100 được dùng lại cho người khác"}
}
```

Người làm việc này là **VACUUM**. Dọn rác chỉ là một nửa công việc của nó, nửa kia là đóng băng. Tắt autovacuum "cho nhẹ máy" là tắt luôn cả phần này.
