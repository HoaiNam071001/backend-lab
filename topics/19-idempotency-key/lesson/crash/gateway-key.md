```go
resp := gateway.Charge(ctx, ChargeParams{
    Amount:         100,
    IdempotencyKey: key,        // đưa key cho cả phía bên kia
})
```

**Ý tưởng:** không cố đoán tiền đã trừ hay chưa. Cứ gọi lại, và để **cổng thanh toán** tự nhận ra đây là yêu cầu cũ.

```timeline
{
  "title": "Truyền key qua từng chặng",
  "lanes": ["Client", "Server", "Cổng thanh toán"],
  "mem": {"đã trừ": 100, "key trong DB": "đang xử lý (quá hạn)"},
  "steps": [
    {"lane": 0, "kind": "retry", "text": "gọi lại, key K"},
    {"lane": 1, "kind": "lock", "text": "quá hạn → giành lại K", "set": {"key trong DB": "đang xử lý"}},
    {"lane": 1, "kind": "send", "text": "trừ 100, key K"},
    {"lane": 2, "kind": "ok", "text": "K quen → trả kết quả cũ", "note": "Không trừ thêm đồng nào."},
    {"lane": 1, "kind": "write", "text": "lưu câu trả lời", "set": {"key trong DB": "đã xong"}},
    {"lane": 0, "kind": "ok", "text": "nhận mã giao dịch"}
  ],
  "end": {"ok": true, "text": "Trừ một lần, client có câu trả lời"}
}
```

👉 Trừ **1 lần**, client có câu trả lời ở lần gọi thứ ba.

**Hạn giữ chỗ phải dài hơn lời gọi chậm nhất**, nếu không người thứ hai sẽ giành chỗ trong khi người đầu vẫn đang làm. Ở đây điều đó vẫn an toàn cho tiền, vì cổng nhận ra key.

**Cổng không hỗ trợ key thì sao?** Gửi kèm mã đơn hàng, và trước khi làm lại thì **hỏi trước**: "đơn 42 đã có giao dịch nào chưa?". Kèm job đối soát hằng ngày (chủ đề 28).
