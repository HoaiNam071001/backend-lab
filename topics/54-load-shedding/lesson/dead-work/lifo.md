```go
r := queue[len(queue)-1]      // lấy người MỚI NHẤT
```

**Ý tưởng:** nghe bất công, nhưng thử nghĩ. Khi quá tải, người đứng đầu hàng đã chờ gần hết kiên nhẫn. Người vừa tới thì còn nguyên 300 ms. Phục vụ người vừa tới là chắc thành công nhất.

👉 **1.050 khách** được phục vụ, xấp xỉ cách trước. Khác biệt nằm ở độ trễ: p50 chỉ **22 ms** thay vì 288 ms.

| | Bỏ theo hạn (FIFO) | Mới nhất trước (LIFO) |
|---|---|---|
| Ai được phục vụ | Người đã chờ lâu | Người vừa tới |
| Trải nghiệm | Ai cũng chờ sát hạn | Đa số rất nhanh, một số lỗi hẳn |
| Lúc không quá tải | Như nhau | Như nhau, vì hàng rỗng |

Facebook từng mô tả cách "adaptive LIFO": bình thường thì FIFO, bắt đầu tắc thì chuyển sang LIFO.

**Đừng dùng LIFO** khi thứ tự có ý nghĩa, ví dụ xếp hàng mua vé.
