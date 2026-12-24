Công ty có một **service registry** (như Consul): danh bạ ghi server nào đang ở địa chỉ nào. Mọi dịch vụ hỏi nó để tìm nhau. Hệ thống giám sát cũng vậy, để biết phải đi đo những ai.

Hôm nay chính registry chết.

```timeline
{
  "title": "Mất điện, và đèn pin cắm vào ổ điện",
  "lanes": ["Registry", "20 dịch vụ", "Giám sát", "Người trực"],
  "mem": {"dashboard": "đủ 20 dịch vụ"},
  "steps": [
    {"lane": 0, "kind": "fail", "text": "chết"},
    {"lane": 1, "kind": "fail", "text": "không tìm được nhau, lỗi hàng loạt"},
    {"lane": 2, "kind": "read", "text": "hỏi registry: phải đo ai?"},
    {"lane": 2, "kind": "fail", "text": "không có câu trả lời → không đo ai cả", "set": {"dashboard": "trống trơn"}},
    {"lane": 3, "kind": "wait", "text": "mở dashboard: không có gì để xem", "note": "Không biết cái nào chết trước, cũng không biết nên sửa cái gì."}
  ],
  "end": {"ok": false, "text": "Công cụ tìm nguyên nhân chết cùng lúc với nguyên nhân"}
}
```

[Roblox, 10/2021](https://about.roblox.com/newsroom/2022/01/roblox-return-to-service-10-28-10-31-2021): 73 giờ ngừng hoạt động. Hệ thống giám sát dựa vào chính Consul đang hỏng, nên việc chẩn đoán chậm đi rất nhiều.

Bài này mô phỏng bằng thời gian ảo.
