Hai server gọi nhau qua mạng: shop gửi lệnh chuyển tiền tới ngân hàng. Làm sao ngân hàng biết lệnh đó **thật sự do shop gửi**, và **không ai sửa** trên đường đi?

HTTPS đã mã hóa rồi, còn lo gì? HTTPS chỉ bảo vệ từng **đoạn dây**. Giữa đường còn có proxy, load balancer, log, hàng đợi. Ai đọc được request ở những chỗ đó thì có thể sửa rồi gửi tiếp.

```timeline
{
  "title": "Sửa request giữa đường",
  "lanes": ["Shop", "Kẻ xấu", "Ngân hàng"],
  "mem": {"số tiền nhận được": "chưa có"},
  "steps": [
    {"lane": 0, "kind": "send", "text": "chuyển 10 cho Lan, API key đúng"},
    {"lane": 1, "kind": "read", "text": "lấy được request từ log"},
    {"lane": 1, "kind": "write", "text": "sửa 10 thành 10.000"},
    {"lane": 1, "kind": "send", "text": "gửi tiếp, API key vẫn đúng"},
    {"lane": 2, "kind": "fail", "text": "key đúng → thực hiện", "set": {"số tiền nhận được": "10.000"}}
  ],
  "end": {"ok": false, "text": "Key chứng minh được người gửi, không chứng minh được nội dung"}
}
```

**Chữ ký HMAC** gắn hai thứ lại với nhau. Lấy nội dung cộng một bí mật chỉ hai bên biết, băm ra một chuỗi. Sửa một ký tự của nội dung là chuỗi khác hẳn, và không có bí mật thì không tính lại được. Như con dấu sáp trên phong bì: mở ra là dấu vỡ.
