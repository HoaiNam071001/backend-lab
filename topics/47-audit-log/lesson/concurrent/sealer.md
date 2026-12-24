Tách hai việc ra:

```go
// Request: chỉ ghi việc đã xảy ra, cùng transaction với nghiệp vụ. Không cần biết ai đứng trước.
INSERT INTO events (action) VALUES (...)

// Một tiến trình duy nhất, 20 ms một lượt: nối những việc đã commit vào chuỗi.
SELECT ... FROM events e
WHERE NOT EXISTS (SELECT 1 FROM chain c WHERE c.event_id = e.id) ORDER BY e.id
```

👉 Không rẽ nhánh, và **hơn 2.000 việc/giây**, ngang với cách sai.

Chỉ một người nối thì không có ai để tranh. Đây là mẫu hay gặp: **nhiều người ghi nhanh, một người sắp thứ tự**.

Để ý câu query tìm "chưa có trong chuỗi" chứ không phải "id lớn hơn lần trước". Lý do ở chủ đề 37: việc có id nhỏ có thể commit muộn, và sẽ bị bỏ sót.
