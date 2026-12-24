### Cần nhớ

- Cảnh báo có nhiều báo nhầm thì **bằng không có cảnh báo**.
- "Chưa thấy" khác "bị mất". Phân biệt bằng thời gian chờ.
- So theo **mã giao dịch**, đừng so theo ngày. Nếu phải lấy theo ngày, lấy dư mỗi đầu một ngày rồi so theo mã.
- Lưu thời gian bằng `timestamptz`, và ghi rõ múi giờ trong tài liệu trao đổi với đối tác.

### Một chuyện có thật

Tháng 10/2018, GitHub mất kết nối giữa hai trung tâm dữ liệu trong **43 giây**. Hai bên đều kịp nhận những lần ghi mà bên kia không có. Họ mất hơn **24 giờ** để phục hồi, và sau đó còn phải so lại từng phần dữ liệu lệch. Khi hai nơi cùng nhận ghi, đối soát là việc chắc chắn sẽ tới.

### Nên theo dõi

- Số sai lệch mỗi ngày, theo từng loại
- **Giờ chạy xong gần nhất** của job. Job chết thì cũng không có cảnh báo nào, trông y hệt như mọi thứ đang tốt

### Câu hỏi phỏng vấn hay gặp

- Job đối soát báo 200 sai lệch mỗi sáng và đều là báo nhầm. Bạn sửa thế nào?
- Đối soát với bên thứ ba khác múi giờ thì cần chú ý gì?
