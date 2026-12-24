```
SET sp:7 ... EX 60
```

Key nào cũng có hạn. Lệnh xóa bị mất thì tệ nhất là 60 giây sau tự đọc lại.

👉 Sai lâu nhất **60 giây**, cuối ngày còn **0**.

Rẻ nhất trong mọi cách, và che được cả những lỗi bạn **chưa nghĩ ra**: sửa tay trong database, script chạy quên xóa cache.
