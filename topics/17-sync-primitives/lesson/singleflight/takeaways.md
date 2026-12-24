### Cần nhớ

- Khóa (`"product:42"`) phải chứa **mọi thứ** ảnh hưởng tới kết quả. Quên `userID` trong khóa là trả dữ liệu của người này cho người kia.
- Mọi người nhận **cùng một con trỏ**. Đừng sửa kết quả sau khi nhận, vì đó là data race.
- `singleflight` không phải cache. Xong là quên, người đến sau sẽ hỏi lại. Thường dùng kèm cache.
- Chỉ dùng cho việc **đọc**. Gộp hai lệnh trừ tiền thành một là mất một lần trừ tiền.

### Câu hỏi phỏng vấn hay gặp

- Cache hết hạn đúng lúc đông khách, DB sập. Xử lý thế nào?
- `singleflight` có nhược điểm gì khi lời gọi bị treo?
