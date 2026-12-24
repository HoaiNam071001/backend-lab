```go
if err := breaker.Allow(); err != nil {
    return fallback()                     // đang mở: khỏi gọi, trả lời ngay
}
err := callRecommend(ctx)
breaker.Report(err)                       // 5 lỗi liên tiếp thì mở
```

**Circuit breaker** là cầu dao điện: thấy chập nhiều lần thì tự ngắt, khỏi thử nữa.

```timeline
{
  "title": "Cầu dao ngắt",
  "lanes": ["Request gợi ý", "Breaker", "Dịch vụ gợi ý"],
  "mem": {"breaker": "đóng", "lỗi liên tiếp": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "gọi"},
    {"lane": 2, "kind": "fail", "text": "timeout × 5", "set": {"lỗi liên tiếp": 5}},
    {"lane": 1, "kind": "lock", "text": "ngắt", "set": {"breaker": "mở"}},
    {"lane": 0, "kind": "info", "text": "gọi → từ chối ngay", "note": "Không chờ 300 ms, không giữ chỗ, và không làm phiền dịch vụ đang ốm."},
    {"lane": 1, "kind": "info", "text": "1 giây sau: thử một request", "set": {"breaker": "nửa mở"}},
    {"lane": 2, "kind": "fail", "text": "vẫn treo", "set": {"breaker": "mở"}}
  ],
  "end": {"ok": true, "text": "Thanh toán không bị ảnh hưởng"}
}
```

👉 **100% thanh toán** thành công, nhưng p99 là **150 ms**, cao hơn bulkhead. Vì trong 0,3 giây đầu, breaker chưa kịp thấy lỗi nào, gợi ý vẫn chiếm hết 50 chỗ một lúc.

| | Bulkhead | Breaker |
|---|---|---|
| Chặn | Chiếm quá nhiều chỗ | Gọi vào chỗ biết chắc là hỏng |
| Có tác dụng | Ngay lập tức | Sau khi đã thấy đủ lỗi |
| Giúp dịch vụ bên kia gượng dậy | Một phần | Có |

Hai cái bổ sung cho nhau, hệ thống quan trọng dùng cả hai.
