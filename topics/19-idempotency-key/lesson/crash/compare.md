Server chết sau khi cổng đã trừ tiền:

| Cách | Trừ tiền | Client có câu trả lời |
|---|---|---|
| Báo 409 | 1 lần | Không bao giờ |
| Quá hạn thì làm lại | **2 lần** | Có |
| Làm lại, kèm key cho cổng | 1 lần | Có |

Hai cách đầu là hai cực: quá thận trọng và quá liều. Chỉ khi phía bên kia cũng idempotent thì mới có được cả hai.
