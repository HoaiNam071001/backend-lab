Mỗi đơn hàng đi qua 5 trạng thái: đặt, trả tiền, đóng gói, gửi, đã giao. Mỗi trạng thái là một message. Xử lý sai thứ tự thì đơn đã giao lại quay về "đang đóng gói".

Kafka chia topic thành nhiều **partition** để nhiều consumer làm song song. Và nó chỉ hứa thứ tự **trong một partition**:

```timeline
{
  "title": "Cùng một đơn, hai làn đường",
  "lanes": ["Partition 0", "Partition 1", "Database"],
  "mem": {"đơn 7": "đã gửi"},
  "steps": [
    {"lane": 0, "kind": "wait", "text": "\"đóng gói\" kẹt sau một message chậm"},
    {"lane": 1, "kind": "read", "text": "\"đã giao\""},
    {"lane": 2, "kind": "write", "text": "đơn 7 = đã giao", "set": {"đơn 7": "đã giao"}},
    {"lane": 0, "kind": "read", "text": "\"đóng gói\", giờ mới tới lượt"},
    {"lane": 2, "kind": "write", "text": "đơn 7 = đóng gói", "set": {"đơn 7": "đóng gói"}}
  ],
  "end": {"ok": false, "text": "Khách cầm hàng rồi, app báo đang đóng gói"}
}
```

Như siêu thị có 6 quầy: trong một quầy ai đứng trước tính tiền trước, còn giữa hai quầy thì không ai biết.

Bài này là **Kafka thu nhỏ** chạy theo thời gian ảo: 1.000 đơn, 6 partition, thỉnh thoảng có message xử lý chậm.
