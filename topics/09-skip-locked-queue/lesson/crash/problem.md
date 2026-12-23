Worker nhận job, đổi trạng thái thành `running`, rồi... máy bị tắt. Có thể do deploy, hết bộ nhớ, hoặc mất điện.

```timeline
{
  "title": "Worker chết giữa chừng",
  "lanes": ["Worker 1", "Worker 2"],
  "mem": {"job 5": "pending"},
  "steps": [
    {"lane": 0, "kind": "write", "text": "nhận job 5", "set": {"job 5": "running"}},
    {"lane": 0, "kind": "fail", "text": "máy tắt", "note": "Không ai chạy tới dòng đổi thành done."},
    {"lane": 1, "kind": "read", "text": "tìm job pending", "note": "Job 5 đang là running nên bị bỏ qua. Worker 2 tưởng có người đang làm."}
  ],
  "end": {"ok": false, "text": "Job 5 nằm ở running mãi mãi, không ai báo lỗi"}
}
```

`defer` hay `recover` không cứu được, vì cả tiến trình đã chết. Cần có ai đó **bên ngoài** nhận ra.
