```go
var v map[string]any
json.Unmarshal(body, &v)
again, _ := json.Marshal(v)           // tưởng là giống body
ok := verify(sig, sign(again))
```

👉 Bấm **Chạy** rồi mở nhật ký. **4/5** webhook thật bị từ chối oan:

| Họ gửi | Bạn đem đi ký | Khác ở |
|---|---|---|
| `{"amount": 10, ...}` | `{"amount":10,...}` | Dấu cách |
| `{"id":..,"amount":..}` | `{"amount":..,"id":..}` | Thứ tự khóa |
| `10.00` | `10` | Cách viết số |
| `trà & bánh` | `trà \u0026 bánh` | Ký tự đặc biệt |

Cái duy nhất khớp là trường hợp may mắn. Vì vậy test với một mẫu đơn giản thì **xanh**, lên production thì lúc được lúc không.
