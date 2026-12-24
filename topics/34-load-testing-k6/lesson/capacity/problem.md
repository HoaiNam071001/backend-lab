Sếp hỏi: "hệ thống chịu được bao nhiêu request mỗi giây?" Cam kết với khách là 99% request dưới **200 ms**.

Server có 4 worker, mỗi request trung bình 20 ms. Tính nhẩm: 4 × 50 = **200 request mỗi giây**. Nhưng khách không tới đều như đồng hồ:

```timeline
{
  "title": "Gần đầy thì hàng dài ra rất nhanh",
  "lanes": ["Mức tải", "Chuyện xảy ra"],
  "steps": [
    {"lane": 0, "kind": "info", "text": "60% trần"},
    {"lane": 1, "kind": "ok", "text": "p99 khoảng 100 ms"},
    {"lane": 0, "kind": "info", "text": "75% trần"},
    {"lane": 1, "kind": "ok", "text": "p99 khoảng 125 ms"},
    {"lane": 0, "kind": "info", "text": "90% trần"},
    {"lane": 1, "kind": "fail", "text": "p99 khoảng 290 ms"},
    {"lane": 0, "kind": "info", "text": "trên 100%"},
    {"lane": 1, "kind": "fail", "text": "hàng dài ra mãi, không bao giờ hết"}
  ],
  "end": {"ok": false, "text": "Thêm chút tải ở gần trần là vỡ"}
}
```

Như đường cao tốc: 70% xe thì chạy bon bon, 95% thì chỉ cần một người phanh là kẹt cả đoạn.

Ba cách test chọn ba con số. Sau đó bài chạy thật **10 phút** ở mức đã chọn để xem ai nói đúng.
