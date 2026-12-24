Hệ thống tự động cập nhật DNS. Một tiến trình tạo ra các **kế hoạch** đánh số 1, 2, 3... Nhiều worker cùng áp dụng kế hoạch, để một worker chết thì vẫn còn worker khác.

Worker cẩn thận kiểm tra trước: "bản của tôi có mới hơn bản đang dùng không?". Rồi mới ghi. Vấn đề là nó có thể **bị khựng** đúng ở giữa: GC, mạng nghẽn, máy quá tải.

```timeline
{
  "title": "Tỉnh dậy và ghi tiếp như chưa có gì",
  "lanes": ["Worker A (chậm)", "Worker B"],
  "mem": {"DNS đang dùng": "bản 1"},
  "steps": [
    {"lane": 0, "kind": "read", "text": "đang dùng bản 1, tôi có bản 2 → ghi được"},
    {"lane": 0, "kind": "wait", "text": "khựng …"},
    {"lane": 1, "kind": "read", "text": "đang dùng bản 1, tôi có bản 5 → ghi được"},
    {"lane": 1, "kind": "write", "text": "ghi bản 5", "set": {"DNS đang dùng": "bản 5"}},
    {"lane": 0, "kind": "info", "text": "tỉnh dậy", "note": "Kết quả kiểm tra của A đã cũ, nhưng A không hề biết mình vừa ngủ."},
    {"lane": 0, "kind": "write", "text": "ghi bản 2", "set": {"DNS đang dùng": "bản 2"}}
  ],
  "end": {"ok": false, "text": "Hệ thống quay ngược về quá khứ"}
}
```

Đây là bước đầu tiên của sự cố AWS tháng 10/2025: DynamoDB ở us-east-1 mất DNS, kéo theo hàng loạt dịch vụ khác. Xem trang **Sự cố thật**.

Không thể sửa bằng cách "làm cho worker đừng bị khựng". Tiến trình nào cũng có thể dừng ở bất kỳ dòng nào, trong bao lâu cũng được.
