| Cách | Trả lời sau | Dữ liệu thật |
|---|---|---|
| Timeout riêng | 380 ms, quá hạn | 2/3, nhưng client đã đi |
| Hạn chung | 300 ms | 1/3 |
| Chia ngân sách | 210 ms | 2/3 |

Đặt **Dịch vụ giá trả lời sau** = 50 ms: cả ba cách đều tốt như nhau. Timeout chỉ quan trọng vào ngày xấu trời, nên phải chủ động thử với dịch vụ chậm.
