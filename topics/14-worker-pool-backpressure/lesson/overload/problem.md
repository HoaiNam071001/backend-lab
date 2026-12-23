Đã có worker pool. Nhưng nếu việc **đến nhanh hơn** worker làm kịp thì sao?

10 worker, mỗi việc 20 ms, làm được 500 việc mỗi giây. Khách gửi tới 1.000 việc mỗi giây. Mỗi giây dư ra 500 việc, và chúng phải nằm **ở đâu đó**.

```timeline
{
  "title": "Đến 1.000/giây, xử lý được 500/giây",
  "lanes": ["Khách", "Hàng đợi", "Worker"],
  "mem": {"đang chờ": 0, "chờ bao lâu": "0 giây"},
  "steps": [
    {"lane": 0, "kind": "send", "text": "giây 1: 1.000 việc"},
    {"lane": 2, "kind": "ok", "text": "xong 500"},
    {"lane": 1, "kind": "wait", "text": "tồn 500", "set": {"đang chờ": 500, "chờ bao lâu": "1 giây"}, "note": "Người đến bây giờ phải chờ 500 việc phía trước, tức 1 giây."},
    {"lane": 0, "kind": "send", "text": "giây 2: 1.000 việc"},
    {"lane": 2, "kind": "ok", "text": "xong 500"},
    {"lane": 1, "kind": "wait", "text": "tồn 1.000", "set": {"đang chờ": 1000, "chờ bao lâu": "2 giây"}},
    {"lane": 0, "kind": "fail", "text": "client hết timeout, bỏ đi", "note": "Nhưng việc của họ vẫn nằm trong hàng. Worker sẽ làm nó cho không ai cả."}
  ],
  "end": {"ok": false, "text": "Worker chạy hết công suất mà gần như không khách nào được phục vụ"}
}
```

**Backpressure** (áp lực ngược) nghĩa là khi quá tải, báo ngược lại cho bên gửi biết để họ chậm lại, thay vì âm thầm nhận hết.
