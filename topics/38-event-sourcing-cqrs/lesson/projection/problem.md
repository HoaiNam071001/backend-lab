Sự kiện rất tốt để ghi, nhưng rất dở để đọc. "10 tài khoản nhiều tiền nhất" mà phải cộng lại mọi sự kiện của mọi người thì quá chậm.

Giải pháp: dựng thêm một bảng `balances` chỉ để đọc. Bảng này gọi là **projection**. Tách phần ghi và phần đọc thành hai mô hình như vậy gọi là **CQRS**.

Giống như kế toán: sổ nhật ký ghi từng khoản, còn tờ tổng kết dán trên tường để ai cũng xem nhanh. Tờ tổng kết phải luôn chép từ sổ ra.

Giờ có hai nơi chứa số liệu, và server có thể chết bất cứ lúc nào:

```timeline
{
  "title": "Chết giữa hai lần ghi",
  "lanes": ["Server", "Sự kiện", "Bảng để đọc"],
  "mem": {"theo sự kiện": 0, "bảng hiện": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "nạp 10"},
    {"lane": 1, "kind": "write", "text": "ghi sự kiện", "set": {"theo sự kiện": 10}},
    {"lane": 0, "kind": "fail", "text": "chết"},
    {"lane": 0, "kind": "info", "text": "bật lại, phục vụ request mới"},
    {"lane": 2, "kind": "info", "text": "vẫn hiện 0", "note": "Không ai nhớ là còn thiếu một lần cập nhật."}
  ],
  "end": {"ok": false, "text": "Khách nạp tiền mà app hiện 0"}
}
```

Bài này ghi 300 sự kiện vào 10 tài khoản, cứ 13 sự kiện thì chết một lần.
