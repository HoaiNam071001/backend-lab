| | Two-phase commit | Transaction riêng + outbox |
|---|---|---|
| Khách khác phải chờ (chết 1 giây) | 1.010 ms | 2,5 ms |
| Khách khác phải chờ (chết 3 giây) | 3.013 ms | không phụ thuộc |
| Thấy được trạng thái dở dang | không | có, 1.076 ms |
| Số dư cuối cùng | đúng | đúng |

Hai cách đều đúng ở đích. Khác nhau ở chỗ ai chịu thiệt **trong lúc** có sự cố.
