```go
cfg.MaxConns = 20   // trước là 5
```

**Có tác dụng thật:** giới hạn tăng từ 50 lên 200 request/giây, nên 60 request qua được. Lần đo mẫu: không lỗi, p99 khoảng 330 ms.

**Nhưng đây là chữa triệu chứng.** Connection vẫn nằm không trong lúc chờ API. Tải tăng thêm vài lần thì lỗi quay lại.

👉 Thử đổi **Số request cùng lúc** thành 200 rồi chạy lại: bản này cũng thất bại.

| Ưu | Nhược |
|---|---|
| Sửa một dòng cấu hình, cứu nguy nhanh | Postgres có giới hạn tổng (`max_connections`, mặc định 100) |
| | 10 instance × 20 connection = 200, DB từ chối kết nối |
| | Quá nhiều connection cùng chạy làm DB **chậm đi** vì tranh CPU và đĩa |

**Dùng khi:** đã chắc connection được trả sớm mà vẫn thiếu. Con số hay dùng để bắt đầu đo: khoảng 2 lần số nhân CPU của DB cho **tổng** các instance.
