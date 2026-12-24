App gọi Gateway, Gateway gọi Order, Order gọi DB. Mỗi đội đều cẩn thận: "gọi lỗi thì thử lại, tối đa 3 lần". Từng đội đều đúng. Gộp lại thì:

```timeline
{
  "title": "3 × 3 × 3",
  "lanes": ["App", "Gateway", "Order", "DB (đang hỏng)"],
  "mem": {"lời gọi tới DB": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "bấm một lần"},
    {"lane": 1, "kind": "send", "text": "gọi Order lần 1"},
    {"lane": 2, "kind": "retry", "text": "thử DB 3 lần", "set": {"lời gọi tới DB": 3}},
    {"lane": 1, "kind": "retry", "text": "Order lỗi → thêm 2 lần", "set": {"lời gọi tới DB": 9}, "note": "Mỗi lần gọi lại Order, Order lại thử DB 3 lần nữa."},
    {"lane": 0, "kind": "retry", "text": "Gateway lỗi → thêm 2 lần", "set": {"lời gọi tới DB": 27}},
    {"lane": 3, "kind": "fail", "text": "27 lời gọi cho một lần bấm"}
  ],
  "end": {"ok": false, "text": "Đúng lúc DB yếu nhất thì tải tăng 27 lần"}
}
```

Retry qua nhiều tầng thì **nhân**, không phải cộng. DB chỉ hơi quá tải, vài request lỗi, retry nhân tải lên, DB lỗi nhiều hơn, retry nhiều hơn nữa.
