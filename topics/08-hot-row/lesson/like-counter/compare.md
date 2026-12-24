Lần đo mẫu, 300 like, 20 người, giữ khóa 5 ms:

| Cách | Thời gian | Like mỗi giây | Câu UPDATE bộ đếm |
|---|---|---|---|
| Một dòng | 1.806 ms | 166 | 300 |
| 16 ngăn | 203 ms | 1.475 | 300 |
| Gom trong RAM | 106 ms | 2.822 | 3 |

Tăng **Phần còn lại của transaction** lên 20 ms rồi chạy lại. Bản một dòng chậm đi hơn 4 lần (đo được 8.437 ms). Thời gian **giữ khóa** quyết định trần, không phải thời gian của câu `UPDATE`.
