Trang chi tiết đơn hàng cần dữ liệu từ 5 dịch vụ. Gọi lần lượt thì chậm, nên gọi song song. Câu hỏi khó là: **một cái lỗi thì sao?**

```timeline
{
  "title": "Thanh toán lỗi sau 30 ms",
  "lanes": ["Handler", "Thanh toán", "Kho", "Vận chuyển"],
  "mem": {"client đã chờ": "0 ms"},
  "steps": [
    {"lane": 0, "kind": "send", "text": "gọi cả ba cùng lúc"},
    {"lane": 1, "kind": "fail", "text": "lỗi 500", "set": {"client đã chờ": "30 ms"}, "note": "Từ giây phút này, kết quả của hai dịch vụ kia không còn giá trị."},
    {"lane": 2, "kind": "info", "text": "vẫn đang làm …"},
    {"lane": 3, "kind": "info", "text": "vẫn đang làm …"},
    {"lane": 0, "kind": "wait", "text": "chờ cho đủ", "set": {"client đã chờ": "300 ms"}},
    {"lane": 0, "kind": "fail", "text": "giờ mới báo lỗi, hoặc quên luôn"}
  ],
  "end": {"ok": false, "text": "Chờ 300 ms cho thứ đã biết là hỏng từ 30 ms"}
}
```

Làm đúng cần ba điều: chờ tất cả kết thúc, **trả lỗi ra ngoài**, và **dừng những cái còn lại**.
