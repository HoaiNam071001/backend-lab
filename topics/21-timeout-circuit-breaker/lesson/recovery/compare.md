Dịch vụ chết 0,5 giây, chạy 3 giây:

| Cách | Sập lại | Lời gọi tới dịch vụ | Cuối cùng |
|---|---|---|---|
| Không breaker | 9 lần | 1.199 | Không hồi phục |
| Breaker không half-open | 6 lần | 88 | Không hồi phục |
| Breaker có half-open | 0 | 884 | 100% thành công |

Tăng **Lúc còn lạnh chịu được** lên 20 rồi chạy lại: cách nào cũng ổn. Half-open quan trọng khi dịch vụ khởi động yếu, mà điều đó thường chỉ biết khi có sự cố.
