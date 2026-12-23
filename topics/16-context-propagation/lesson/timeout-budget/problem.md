Trang chi tiết sản phẩm gọi lần lượt ba dịch vụ: user, giá, tồn kho. Client chỉ chờ 300 ms.

Bạn cẩn thận đặt timeout 300 ms cho **từng** lời gọi. Hôm nay dịch vụ giá bị treo:

```timeline
{
  "title": "Mỗi lời gọi một timeout 300 ms",
  "lanes": ["Client", "Handler"],
  "mem": {"đã trôi qua": "0 ms"},
  "steps": [
    {"lane": 1, "kind": "ok", "text": "user: 40 ms", "set": {"đã trôi qua": "40 ms"}},
    {"lane": 1, "kind": "wait", "text": "giá: treo … hết 300 ms", "set": {"đã trôi qua": "340 ms"}, "note": "Timeout có hoạt động, nhưng đồng hồ của nó bắt đầu lại từ 0."},
    {"lane": 0, "kind": "fail", "text": "hết kiên nhẫn ở 300 ms, bỏ đi"},
    {"lane": 1, "kind": "ok", "text": "tồn kho: 40 ms", "set": {"đã trôi qua": "380 ms"}, "note": "Handler vẫn làm nốt rồi trả lời cho không ai cả."}
  ],
  "end": {"ok": false, "text": "Lời gọi nào cũng đúng hạn, nhưng tổng thì quá hạn"}
}
```

Nếu cả ba dịch vụ cùng treo thì handler mất 900 ms. Thêm một tầng service nữa cũng tự đặt timeout riêng, con số còn nhân lên.
