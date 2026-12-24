```sql
CREATE TABLE active (
    id         int PRIMARY KEY,
    generation int NOT NULL REFERENCES plans (generation)
);
```

**Ý tưởng:** nói cho database biết quy tắc, để nó canh giúp. Con trỏ phải trỏ tới một kế hoạch có thật.

👉 Người trực quay về bản 1 **thành công**. Job dọn dẹp bị từ chối:

```
Job: DB từ chối xóa vì có bản đang được dùng (active_generation_fkey). Để lần sau
```

DNS trả lời `10.0.0.1`. Đây là kết quả tốt nhất trong bốn cách: ý muốn của người trực được thực hiện, và kẻ phải nhường là job dọn dẹp.

| Ưu | Nhược |
|---|---|
| Đúng với **mọi** đoạn code, kể cả code viết sau này | Câu `DELETE` bị từ chối trọn vẹn, nên xóa từng bản một để bản khác vẫn được dọn |
| Người gõ SQL bằng tay cũng không phá được | Chỉ dùng được khi hai bảng cùng một database |
