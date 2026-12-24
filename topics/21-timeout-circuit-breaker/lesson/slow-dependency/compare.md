Server 50 chỗ, 300 request gợi ý mỗi giây, gợi ý bị treo:

| Cách | Thanh toán thành công | Thanh toán p99 | Gợi ý chiếm tối đa |
|---|---|---|---|
| Không timeout | 8% | 21 ms | 50 |
| Timeout 300 ms | 61% | 321 ms | 50 |
| + Bulkhead | 100% | 21 ms | khoảng 10 |
| + Breaker | 100% | 150 ms | 50 (0,3 giây đầu) |

p99 của dòng đầu trông đẹp là một **cái bẫy**: nó chỉ tính những request thành công. Xem độ trễ thì phải xem kèm tỉ lệ thành công.
