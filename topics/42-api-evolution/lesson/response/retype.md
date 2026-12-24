```json
{"id": 1, "amount": {"value": 5000000, "currency": "VND"}}
```

👉 Cũng 120 người bị hỏng, nhưng lần này app **báo lỗi**: `cannot unmarshal object into ... int64`.

Vẫn sai, chỉ là đỡ sai hơn cách trên: lỗi ầm ĩ thì phát hiện trong vài phút. Cả hai đều gọi là **breaking change**.
