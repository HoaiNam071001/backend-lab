### Chọn cách nào

| Tình huống | Dùng |
|---|---|
| Danh sách cha kèm một hoặc nhiều danh sách con | `= ANY($1)`, mỗi bảng con một query |
| Quan hệ một-một, cần lọc theo cả hai bảng | `JOIN` |
| Nhiều câu SQL khác nhau, hoặc ghi hàng loạt | `pgx.Batch` |

### Cần nhớ

- Có query nằm trong `for` là phải nghi ngờ.
- N+1 cũng xảy ra với **HTTP và gRPC**: gọi service khác trong vòng lặp. Cách sửa giống hệt: thêm API nhận một danh sách ID.
- GraphQL rất hay dính, vì mỗi trường tự tải dữ liệu. Giải pháp quen thuộc là **DataLoader**: chờ một nhịp ngắn, gom các ID rồi gọi một lần.
- Chạy các query song song bằng goroutine **không** sửa được lỗi, chỉ chuyển áp lực sang connection pool (chủ đề 01).

### Câu hỏi phỏng vấn hay gặp

- N+1 là gì? Bạn phát hiện nó ở production bằng cách nào?
- Khi nào JOIN không phải lựa chọn tốt?
