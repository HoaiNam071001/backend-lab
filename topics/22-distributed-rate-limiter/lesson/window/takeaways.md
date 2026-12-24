### Cần nhớ

- Không chắc thì chọn **token bucket**: ít bộ nhớ, và chỉnh được độ dồn dập.
- Cần đếm chính xác (tính tiền theo lượt gọi) thì nhớ từng request.

### Cách ở giữa

**Sliding window counter**: giữ số đếm của ô này và ô trước, rồi ước lượng. Đang ở 30% của giây này thì tính `đếm_này + 70% × đếm_trước`. Chỉ 2 số mà gần đúng. Cloudflare dùng cách này.

### Đừng quên đồng hồ

Mười server có mười đồng hồ lệch nhau. Trên Redis, lấy giờ bằng lệnh `TIME` bên trong Lua script, để mọi người dùng chung một đồng hồ.

### Câu hỏi phỏng vấn hay gặp

- Fixed window có lỗ hổng gì?
- Token bucket và leaky bucket khác nhau thế nào? (Token bucket cho dồn dập, leaky bucket rót ra đều đều.)
