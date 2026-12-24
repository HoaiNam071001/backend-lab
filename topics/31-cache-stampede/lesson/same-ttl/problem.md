Deploy xong, bạn chạy script nạp sẵn cache cho 10.000 sản phẩm, key nào cũng sống **5 phút**. Mọi thứ êm đẹp, cho tới đúng 5 phút sau:

```timeline
{
  "title": "Cùng sinh ra thì cùng chết",
  "lanes": ["Cache", "Database"],
  "mem": {"query trong giây này": 0},
  "steps": [
    {"lane": 0, "kind": "write", "text": "phút 0: nạp 10.000 key"},
    {"lane": 0, "kind": "ok", "text": "phút 1 đến 4: êm ru"},
    {"lane": 0, "kind": "fail", "text": "phút 5:00: tất cả hết hạn"},
    {"lane": 1, "kind": "fail", "text": "2.000 query trong một giây", "set": {"query trong giây này": 2000}},
    {"lane": 0, "kind": "info", "text": "nạp lại xong, lại cùng hạn 5 phút"},
    {"lane": 1, "kind": "fail", "text": "phút 10:00: lặp lại", "set": {"query trong giây này": 2000}}
  ],
  "end": {"ok": false, "text": "Cứ 5 phút database lại giật một cái"}
}
```

Singleflight không giúp được: đây là 10.000 key **khác nhau**.
