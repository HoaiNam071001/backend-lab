### Chọn cỡ đợt và thời gian chờ

- Đợt đầu phải đủ lớn để **đếm được lỗi**. 1% server mà cả phút chỉ có 3 request thì không kết luận được gì.
- Chờ đủ lâu để lỗi kịp lộ ra. Rò rỉ bộ nhớ cần hàng giờ, không phải 5 phút.
- Lỗi càng nhẹ càng khó thấy. Trong bài, ngưỡng là hơn nhóm cũ 1 điểm phần trăm, nên một luật chặn nhầm 0,5% sẽ **đi lọt** cả bốn đợt.

### Cần khẩn cấp thì sao?

Đang bị tấn công thì không thể chờ 20 phút. Có thể rút ngắn các đợt, nhưng **đừng bỏ hẳn**: vá vội lúc đang có sự cố là lúc dễ sai nhất.

### Áp dụng cho mọi thứ thay đổi hành vi

Code, cấu hình, feature flag, luật chặn, migration. Nếu nó có thể làm hỏng hệ thống thì nó xứng đáng được phát từng đợt.

### Câu hỏi phỏng vấn hay gặp

- Canary khác blue-green và rolling deploy ở đâu?
- Vì sao so với nhóm đối chứng tốt hơn so với một ngưỡng cố định?
