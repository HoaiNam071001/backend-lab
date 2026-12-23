```go
queue <- req     // đầy thì đứng chờ, không nhận thêm
```

**Ý tưởng:** không từ chối, nhưng bên gửi **bị giữ lại** cho tới khi có chỗ. Nhờ vậy bên gửi tự chậm lại bằng đúng tốc độ xử lý.

Lần đo mẫu: bên gửi chỉ phát ra 791 việc thay vì 1.498, và cả 791 đều xong kịp hạn. Không mất việc nào.

| Ưu | Nhược |
|---|---|
| Không mất việc nào | Bên gửi phải là thứ **có thể chờ** |
| Code ngắn nhất | Dùng cho HTTP thì chỉ dời hàng đợi sang chỗ khác: request vẫn dồn lại ở tầng kết nối |

**Dùng khi:** bạn điều khiển được bên gửi: đọc file, đọc Kafka (cứ để message nằm lại trong Kafka), chạy batch.

Hai cách có thể kết hợp: chờ tối đa 50 ms, vẫn đầy thì từ chối.
