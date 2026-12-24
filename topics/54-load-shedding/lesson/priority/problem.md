Quá tải gấp đôi thì phải từ chối một nửa. Không tránh được. Câu hỏi là: **từ chối ai?**

Server nhận 1.000 request mỗi giây, trong đó 200 là **thanh toán**, 800 là **thống kê** mà app tự gửi ngầm. Xử lý được khoảng 500. Tức là dư sức làm **mọi** thanh toán, nếu biết chọn.

```timeline
{
  "title": "Từ chối không nhìn mặt",
  "lanes": ["Thống kê", "Hàng đợi (đầy)", "Thanh toán"],
  "mem": {"thanh toán mất": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "lượt cuộn trang của khách"},
    {"lane": 1, "kind": "ok", "text": "vừa trống 1 chỗ → nhận"},
    {"lane": 2, "kind": "send", "text": "trả 2 triệu đồng"},
    {"lane": 1, "kind": "fail", "text": "đầy → 503", "set": {"thanh toán mất": 1}},
    {"lane": 0, "kind": "send", "text": "lượt cuộn trang khác"},
    {"lane": 1, "kind": "ok", "text": "vừa trống 1 chỗ → nhận", "note": "Thống kê đông gấp 4 nên giành được đa số chỗ."}
  ],
  "end": {"ok": false, "text": "Mất tiền thật để giữ số liệu cuộn trang"}
}
```

Như phòng cấp cứu: khi quá đông, không ai khám theo thứ tự đến trước.
