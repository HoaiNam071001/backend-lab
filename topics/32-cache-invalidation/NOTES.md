# Ghi chú: Cache invalidation

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Dữ liệu nằm ở cả database và cache, không có transaction chung. Sai thứ tự hoặc mất một lệnh xóa là cache giữ giá cũ, có khi mãi mãi.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/32-cache-invalidation/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Chen nhau**: 20.000 lần, mỗi lần 2 người sửa và 3 người xem.

| Cách | Kẹt giá cũ |
| --- | --- |
| Xóa cache rồi ghi database | 4.143 |
| Ghi database rồi ghi cache | 1.091 |
| Ghi database rồi xóa cache | 446 |
| So phiên bản | 0 |

**Lệnh xóa bị mất**: 2.000 lần sửa trong 24 giờ, mất 20 lệnh.

| Cách | Sai lâu nhất | Cuối ngày còn sai |
| --- | --- | --- |
| Chỉ xóa | 76.556 giây (21 giờ) | 8 |
| Xóa + hạn 60 giây | 60 giây | 0 |
| Xóa qua hàng đợi | 1 giây | 0 |

## Cách chọn và vì sao

- Mặc định: ghi database, COMMIT, xóa cache, key nào cũng có hạn.
- Giá tiền, quyền, tồn kho: thêm so phiên bản.
- Cần nhanh và chắc: xóa qua outbox.

## Đánh đổi và giới hạn

- Bài này là mô phỏng viết bằng Go, chạy theo thời gian ảo và hạt giống cố định, nên lần nào cũng ra cùng con số. Mức chen lấn cố tình rất cao, nên hãy nhìn thứ tự giữa các cách, đừng nhìn tỉ lệ.
- So phiên bản cần cột version trong database và Lua script trên Redis.

## Tài liệu nên đọc

- https://redis.io/docs/latest/develop/use/client-side-caching/
- https://www.usenix.org/system/files/conference/nsdi13/nsdi13-final170_update.pdf
- https://learn.microsoft.com/en-us/azure/architecture/patterns/cache-aside

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
