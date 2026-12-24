50 server, mỗi phút tự nạp file luật chặn bot mới nhất. File do một câu query sinh ra. Server cấp sẵn chỗ cho **200 luật**, bình thường chỉ có 120.

Một hôm ai đó đổi quyền trên database, câu query bỗng trả về **mỗi luật hai lần**. 240 luật.

```timeline
{
  "title": "Không ai deploy gì cả",
  "lanes": ["Bộ sinh file", "50 server", "Khách hàng"],
  "mem": {"server sống": 50},
  "steps": [
    {"lane": 0, "kind": "write", "text": "file mới: 240 luật"},
    {"lane": 1, "kind": "read", "text": "tất cả cùng nạp, trong một phút"},
    {"lane": 1, "kind": "fail", "text": "vượt 200 → panic", "set": {"server sống": 0}},
    {"lane": 1, "kind": "retry", "text": "khởi động lại, nạp đúng file đó, panic tiếp", "note": "Khởi động lại không cứu được, vì nguyên nhân nằm ở file."},
    {"lane": 2, "kind": "fail", "text": "toàn lỗi 5xx"}
  ],
  "end": {"ok": false, "text": "Một file dữ liệu làm được điều mà bug trong code khó làm: hạ mọi server cùng lúc"}
}
```

Đây là chuyện thật: [Cloudflare, 18/11/2025](https://blog.cloudflare.com/18-november-2025-outage/), một phần lớn internet lỗi theo.

Bài này mô phỏng bằng thời gian ảo: một giờ sự cố chạy xong trong tích tắc.
