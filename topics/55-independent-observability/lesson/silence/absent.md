```yaml
alert: NoData
expr: absent(up{job="payment"})      # số liệu biến mất cũng là một tín hiệu
for: 3m
```

👉 **2 trên 3.** Dịch vụ chết hẳn giờ bị phát hiện sau khoảng 3 phút im lặng.

Vẫn lọt kiểu cuối: hệ thống giám sát chết. Luật này do chính nó chạy, nên nó chết thì luật cũng chết theo. Không ai tự báo tin mình đã chết được.
