1 request thật, 20 bản gửi lại sau 2 giây, 1 bản sau hơn một giờ:

| Cách | Lọt ngay | Lọt sau 1 giờ | Phải nhớ |
|---|---|---|---|
| Chỉ chữ ký | 20 | 1 | 0 |
| + timestamp | 20 | 0 | 0 |
| + nonce | 0 | 0 | 2 nonce |

Tăng **Số bản gửi lại** lên 1.000: bản cuối vẫn chặn hết, và vẫn chỉ phải nhớ **2** nonce. Kẻ xấu gửi lại nhiều không làm đầy bộ nhớ của bạn.
