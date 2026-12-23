Cần gửi email, tạo hóa đơn, xử lý ảnh ở phía sau. Thay vì dựng thêm Kafka hay RabbitMQ, ta dùng luôn một bảng Postgres làm hàng đợi:

```sql
CREATE TABLE jobs (id int PRIMARY KEY, status text DEFAULT 'pending');
```

Nhiều worker cùng lấy việc từ bảng này. Câu hỏi khó là: **làm sao để hai worker không lấy trùng một job?**

```timeline
{
  "title": "Hai worker cùng tìm job đầu tiên",
  "lanes": ["Worker 1", "Worker 2"],
  "mem": {"job 1": "pending", "email đã gửi": 0},
  "steps": [
    {"lane": 0, "kind": "read", "text": "SELECT job pending → 1"},
    {"lane": 1, "kind": "read", "text": "SELECT job pending → 1", "note": "Worker 1 chưa kịp đổi trạng thái, nên worker 2 cũng thấy job 1."},
    {"lane": 0, "kind": "write", "text": "UPDATE → running", "set": {"job 1": "running"}},
    {"lane": 1, "kind": "write", "text": "UPDATE → running", "set": {"job 1": "running"}},
    {"lane": 0, "kind": "send", "text": "gửi email", "set": {"email đã gửi": 1}},
    {"lane": 1, "kind": "send", "text": "gửi email", "set": {"email đã gửi": 2}}
  ],
  "end": {"ok": false, "text": "Khách nhận hai email giống nhau"}
}
```

Đây chính là race condition của chủ đề 12, chỉ khác là xảy ra giữa các tiến trình, nên mutex trong Go không giúp được.
