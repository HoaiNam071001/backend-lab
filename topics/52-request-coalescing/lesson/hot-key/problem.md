Một server chat triệu người, admin gõ `@everyone`. Tất cả cùng mở **một kênh**. 2.000 request mỗi giây, cùng hỏi database đúng một câu.

Database chịu được **500 query/giây**. Các kênh khác chỉ có 100 request/giây, và chẳng liên quan gì.

```timeline
{
  "title": "Hàng xóm vạ lây",
  "lanes": ["Kênh nóng", "Database (10 chỗ)", "Kênh khác"],
  "mem": {"hàng chờ": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "2.000 query mỗi giây, giống hệt nhau"},
    {"lane": 1, "kind": "wait", "text": "10 chỗ đầy, còn lại xếp hàng", "set": {"hàng chờ": 1500}},
    {"lane": 2, "kind": "send", "text": "một query bình thường"},
    {"lane": 2, "kind": "wait", "text": "đứng cuối hàng", "note": "Database không biết query nào quan trọng hơn."},
    {"lane": 2, "kind": "fail", "text": "hết 300 ms, bỏ cuộc"}
  ],
  "end": {"ok": false, "text": "1.999 query thừa làm chết những người không liên quan"}
}
```

Chuyện này gọi là **hot partition**. [Discord](https://discord.com/blog/how-discord-stores-trillions-of-messages) gặp đúng như vậy: một kênh đông làm chậm cả cụm database.
