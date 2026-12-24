### Khi nào cần tới mức này

Gộp trên từng server là đủ cho đa số hệ thống: với 5 server thì tệ nhất cũng chỉ 5 query cùng lúc. Chỉ định tuyến theo key khi có **rất nhiều** server, hoặc query rất đắt.

Cách nhẹ hơn: để load balancer tự định tuyến theo URL (Nginx `hash $uri consistent`, Envoy `ring_hash`). Không phải viết thêm dịch vụ.

### Cách khác

Đặt cache chung (Redis) ở giữa. Dễ làm hơn, nhưng key nóng lại dồn vào **một node Redis**. Đó vẫn là hot key, chỉ chuyển sang chỗ chịu được nhiều hơn.

### Cẩn thận

Server phụ trách kênh nóng chết thì mọi người cùng dồn sang server kế tiếp. Nó phải chịu được, nếu không là sập dây chuyền (chủ đề 54).

### Câu hỏi phỏng vấn hay gặp

- singleflight có còn tác dụng khi chạy 50 bản không?
- Định tuyến theo key được gì, mất gì so với rải đều?
