Khi gọi dịch vụ khác, gửi kèm **một header**:

```
traceparent: 00-14d1d476...-a2fb4a7142fcb7ec-01
                └ mã trace   └ mã span đang gọi
```

Bên nhận thấy header thì nối tiếp vào trace đó, thay vì tạo cái mới.

👉 **1 trace**, và cây hiện ra:

```
đơn hàng               ████████████████████████████████████████   266 ms
  thanh toán           ···████████████████████████████████████    244 ms
    chống gian lận     ······██████████████████████████████       200 ms
    ngân hàng          ····································███     20 ms
```

Con số cần nhìn là **thời gian của riêng mình**: tổng thời gian trừ đi phần chờ người khác. Đơn hàng: 266 − 244 = 22 ms. Chống gian lận: 200 ms. Thủ phạm rõ ràng.
