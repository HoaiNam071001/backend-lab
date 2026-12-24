AES-GCM bắt bạn đưa vào một **nonce**: con số dùng một lần cho mỗi lần mã hóa. Nhiều người thấy phiền và để luôn 12 byte 0. Mã hóa vẫn chạy, giải mã vẫn đúng, test vẫn xanh.

Bên trong, GCM dùng khóa và nonce để sinh ra một **chuỗi che** trông ngẫu nhiên, rồi XOR với nội dung. Cùng khóa, cùng nonce thì ra **cùng chuỗi che**.

```timeline
{
  "title": "Hai lần che bằng cùng một tấm vải",
  "lanes": ["Server", "Kẻ xấu"],
  "mem": {"biết": "nội dung do mình viết"},
  "steps": [
    {"lane": 0, "kind": "write", "text": "C1 = ghi chú của kẻ xấu ⊕ CHE"},
    {"lane": 0, "kind": "write", "text": "C2 = bí mật ⊕ CHE", "note": "Cùng khóa, cùng nonce, nên cùng CHE."},
    {"lane": 1, "kind": "read", "text": "C1 ⊕ C2: hai lớp CHE tự khử nhau", "set": {"biết": "ghi chú ⊕ bí mật"}},
    {"lane": 1, "kind": "read", "text": "⊕ ghi chú của mình", "set": {"biết": "bí mật"}, "note": "Không hề đụng tới khóa."}
  ],
  "end": {"ok": false, "text": "Đọc trọn nội dung mà không cần phá AES"}
}
```
