100 request, DB mất 100 ms, người đầu tiên bỏ đi sau 50 ms:

| Cách | Query xuống DB | Người bị lỗi oan |
|---|---|---|
| Ai cần thì gọi | 100 | 0 |
| singleflight, ctx người đầu | 1 | 99 |
| singleflight, ctx riêng | 1 | 0 |

Tăng **Số request** lên 5.000: bản đầu là 5.000 query, bản cuối vẫn 1.
