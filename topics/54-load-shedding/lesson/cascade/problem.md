Bốn máy chạy ở 85% sức, trông rất ổn. Một máy hỏng phần cứng. Load balancer chia phần của nó cho ba máy còn lại. Mỗi máy giờ phải gánh **113%**.

```timeline
{
  "title": "Domino",
  "lanes": ["Máy 1", "Máy 2", "Máy 3", "Máy 4"],
  "mem": {"mỗi máy gánh": "85%"},
  "steps": [
    {"lane": 0, "kind": "fail", "text": "hỏng phần cứng", "set": {"mỗi máy gánh": "113%"}},
    {"lane": 1, "kind": "wait", "text": "hàng đợi dài dần …", "note": "Chỉ dư 13%, nhưng dồn mãi thì RAM cũng hết."},
    {"lane": 1, "kind": "fail", "text": "hết RAM, chết", "set": {"mỗi máy gánh": "170%"}},
    {"lane": 2, "kind": "fail", "text": "chết nhanh hơn", "set": {"mỗi máy gánh": "340%"}},
    {"lane": 3, "kind": "fail", "text": "chết gần như ngay lập tức"}
  ],
  "end": {"ok": false, "text": "Mất 1 máy thành mất cả cụm"}
}
```

Đây là **sập dây chuyền** (cascading failure). Và khởi động lại từng máy cũng không cứu được: máy đầu tiên dậy sẽ nhận toàn bộ tải một mình.

Bài này là **mô phỏng bằng thời gian ảo**, không chạy tải thật, nên kết quả lần nào cũng giống nhau và ra ngay.
