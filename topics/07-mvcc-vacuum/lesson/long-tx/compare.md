| Cách | Dead tuple còn lại | Bảng to gấp |
|---|---|---|
| Một transaction dài | 150.000 | 31 lần |
| Đọc từng phần | 0 | 2 đến 3 lần |
| Tự ngắt sau 200 ms | 0 | 3 đến 5 lần |

Ở cả ba cách, VACUUM chạy **đúng 30 lần như nhau**. Khác biệt duy nhất là có ai giữ snapshot cũ hay không.

Tăng **Số lượt sửa** lên 100: bản đầu xấu đi đều theo số lượt, hai bản kia đứng yên.
