| Cách | Vòng bị sai | Lỗi 40001 | Phải viết thêm gì |
|---|---|---|---|
| `READ COMMITTED` | 20 / 20 | 0 | |
| `REPEATABLE READ` | 0 | 20 | Vòng lặp thử lại |
| `SERIALIZABLE` | 0 | 20 | Vòng lặp thử lại |
| `FOR UPDATE` | 0 | 0 | Hai chữ, chấp nhận chờ |
| `balance = balance + 10` | 0 | 0 | Không gì cả |

Thời gian đo được không dùng để so các cách với nhau: bản `FOR UPDATE` cố tình chờ 150 ms mỗi vòng để bạn thấy B đứng đợi.
