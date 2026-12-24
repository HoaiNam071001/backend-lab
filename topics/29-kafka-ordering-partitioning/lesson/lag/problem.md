Message tới **1.000 cái mỗi giây**. Mỗi consumer làm được 200 cái mỗi giây, vì mỗi cái phải gọi database mất 5 ms. Hàng dài ra. Phần chưa xử lý gọi là **consumer lag**.

Phản xạ đầu tiên: thêm consumer. Nhưng trong một nhóm, mỗi partition chỉ giao cho **một** consumer:

```timeline
{
  "title": "3 quầy, 10 nhân viên",
  "lanes": ["Partition 0", "Partition 1", "Partition 2", "7 consumer còn lại"],
  "steps": [
    {"lane": 0, "kind": "read", "text": "consumer 1"},
    {"lane": 1, "kind": "read", "text": "consumer 2"},
    {"lane": 2, "kind": "read", "text": "consumer 3"},
    {"lane": 3, "kind": "wait", "text": "không còn quầy nào, đứng chơi"}
  ],
  "end": {"ok": false, "text": "Trả tiền cho 10 máy, chạy bằng 3 máy"}
}
```
