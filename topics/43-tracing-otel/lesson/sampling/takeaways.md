### Cần nhớ

- Lấy mẫu ngẫu nhiên thì giữ những thứ **bình thường**, vì phần lớn là bình thường.
- Đừng đếm lỗi bằng trace đã lấy mẫu. Đếm bằng **metric**, metric thì không bỏ sót cái nào.

### Bắt đầu thế nào

1. Ít request (dưới vài trăm mỗi giây): giữ hết, khỏi nghĩ.
2. Nhiều hơn: head sampling 5 đến 10%.
3. Đã từng có sự cố mà không tìm thấy trace: lúc đó mới lên tail sampling.

### Câu hỏi phỏng vấn hay gặp

- Head sampling và tail sampling khác nhau thế nào?
- Vì sao mọi span của một trace phải tới cùng một collector?
