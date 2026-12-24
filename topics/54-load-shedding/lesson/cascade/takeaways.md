### Chạy tối đa bao nhiêu phần trăm?

> Cụm N máy, muốn chịu được mất 1 máy: tải tối đa là (N − 1) / N

| Số máy | Tối đa |
|---|---|
| 2 | 50% |
| 3 | 67% |
| 4 | 75% |
| 10 | 90% |

Đó là khi bỏ qua mọi dao động. Thực tế nên để thấp hơn. Autoscaling giúp, nhưng máy mới mất vài phút mới sẵn sàng, còn domino chỉ mất vài giây.

### Các mồi lửa hay gặp

- Mất một máy hoặc một vùng.
- Deploy: đang khởi động lại từng máy cũng là đang thiếu máy.
- Cache bị xóa: DB nhận tải gấp nhiều lần (chủ đề 31).
- Retry storm (chủ đề 20).

### Thoát ra khi đã sập

Chặn bớt truy cập ở ngoài cùng (chỉ cho 10% vào), chờ cụm đứng vững, rồi mở dần. Đừng bật máy lên từng cái một khi toàn bộ khách đang chờ sẵn.

### Câu hỏi phỏng vấn hay gặp

- Sập dây chuyền là gì, phòng thế nào?
- Cụm 4 máy thì nên chạy tối đa bao nhiêu phần trăm CPU?
- Máy trả `503`, load balancer có nên loại nó ra không?
