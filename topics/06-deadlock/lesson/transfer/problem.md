An chuyển tiền cho Bình. **Đúng lúc đó** Bình cũng chuyển tiền cho An.

Khi `UPDATE` một dòng, Postgres **khóa** dòng đó đến hết transaction. Mỗi giao dịch cần khóa hai dòng: người gửi và người nhận.

Giống hai người gặp nhau ở cây cầu hẹp, mỗi người đã bước lên một đầu. Không ai lùi thì không ai qua được.

```timeline
{
  "title": "Hai giao dịch ngược chiều",
  "lanes": ["Giao dịch 1: An → Bình", "Giao dịch 2: Bình → An"],
  "mem": {"khóa dòng An": "trống", "khóa dòng Bình": "trống"},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "trừ tiền An", "set": {"khóa dòng An": "GD 1"}, "note": "Giao dịch 1 khóa dòng của An."},
    {"lane": 1, "kind": "lock", "text": "trừ tiền Bình", "set": {"khóa dòng Bình": "GD 2"}, "note": "Giao dịch 2 khóa dòng của Bình."},
    {"lane": 0, "kind": "wait", "text": "cộng tiền Bình … chờ", "note": "Dòng Bình đang bị giao dịch 2 giữ."},
    {"lane": 1, "kind": "wait", "text": "cộng tiền An … chờ", "note": "Dòng An đang bị giao dịch 1 giữ. Hai bên chờ nhau thành vòng tròn: deadlock."},
    {"lane": 1, "kind": "fail", "text": "Postgres hủy GD 2", "set": {"khóa dòng Bình": "trống"}, "note": "Sau 1 giây (deadlock_timeout), Postgres kiểm tra, thấy vòng tròn và hủy một bên với lỗi 40P01."},
    {"lane": 0, "kind": "write", "text": "cộng tiền Bình, COMMIT", "set": {"khóa dòng An": "trống"}}
  ],
  "end": {"ok": false, "text": "Một người dùng nhận lỗi, người còn lại phải chờ cả giây"}
}
```

Tiền không bị sai, vì giao dịch bị hủy được hoàn tác toàn bộ. Nhưng **một khách hàng nhận lỗi**, và cả hai giữ khóa suốt 1 giây, kéo theo những giao dịch khác đụng tới An và Bình cũng phải chờ.
