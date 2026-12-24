### Cần nhớ

| Số bit mỗi phần tử | Lọt qua |
|---|---|
| 2 | khoảng 40% |
| 10 | khoảng 1% |
| 15 | khoảng 0,1% |

- Tính cỡ theo số phần tử **trong tương lai**, không phải hôm nay.
- **Không xóa được** phần tử khỏi bloom filter: tắt một bit có thể làm mất phần tử khác. Dựng lại từ database mỗi đêm là cách đơn giản nhất.

### Nhiều server thì sao?

Mỗi server một bản trong RAM thì phải báo cho nhau khi có sản phẩm mới. Để chung trên Redis thì đỡ, nhưng mỗi lần hỏi mất một vòng mạng.

### Câu hỏi phỏng vấn hay gặp

- Một tỷ email, cần kiểm tra email đã đăng ký chưa thật nhanh. Bạn làm thế nào?
- Vì sao không xóa được phần tử khỏi bloom filter?
