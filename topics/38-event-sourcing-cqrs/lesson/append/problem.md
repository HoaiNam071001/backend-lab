Bảng tài khoản thường lưu **kết quả**: `balance = 300`. Event sourcing lưu **những gì đã xảy ra**, và chỉ ghi thêm, không bao giờ sửa:

| stream | version | sự kiện |
|---|---|---|
| tài khoản 1 | 1 | nạp 500 |
| tài khoản 1 | 2 | rút 100 |
| tài khoản 1 | 3 | rút 100 |

Muốn biết số dư thì cộng lại: 500 − 100 − 100 = 300. Giống sao kê ngân hàng, hay lịch sử commit của git.

Lợi: biết chính xác vì sao ra con số đó, và dựng lại được trạng thái ở bất kỳ thời điểm nào.

Nhưng có một câu hỏi: hai người cùng rút tiền thì **khóa cái gì**? Không có dòng "tài khoản" nào để `UPDATE` hay `SELECT ... FOR UPDATE` cả.

```timeline
{
  "title": "Chỉ thêm dòng mới thì không ai đụng ai",
  "lanes": ["Người A", "Bảng sự kiện", "Người B"],
  "mem": {"tổng sự kiện": 100},
  "steps": [
    {"lane": 0, "kind": "read", "text": "cộng sự kiện: còn 100"},
    {"lane": 2, "kind": "read", "text": "cộng sự kiện: còn 100"},
    {"lane": 0, "kind": "write", "text": "thêm: rút 100", "set": {"tổng sự kiện": 0}},
    {"lane": 2, "kind": "write", "text": "thêm: rút 100", "set": {"tổng sự kiện": -100}, "note": "INSERT không đụng dòng nào nên không ai phải chờ ai."}
  ],
  "end": {"ok": false, "text": "Hai sự kiện đều hợp lệ, cộng lại thì âm"}
}
```

Bài này: tài khoản có 500, **10 người** cùng lúc rút 100.
