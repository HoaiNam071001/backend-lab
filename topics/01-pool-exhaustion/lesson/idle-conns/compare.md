Cột cần nhìn là **Connection đã mở**: 162 so với 10.

**Thời gian mỗi đợt** của bản mẫu đo trên Postgres chạy trực tiếp trên Windows, nơi tạo tiến trình rất chậm (350 ms so với 32 ms). Trên Linux hoặc Docker chênh lệch nhỏ hơn, nhưng số connection phải mở thì vẫn như vậy.
