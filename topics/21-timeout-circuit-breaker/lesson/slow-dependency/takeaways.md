### Công thức nên thuộc

> số chỗ bị chiếm = số request mỗi giây × thời gian mỗi request

Thời gian mỗi request tăng từ 20 ms lên 3 giây thì cần gấp 150 lần số chỗ. Không server nào có sẵn từng đó.

### Thứ tự nên làm

1. **Timeout** cho mọi lời gọi ra ngoài. Bắt buộc.
2. **Bulkhead** cho dịch vụ không quan trọng, hoặc hay chậm.
3. **Breaker** cho dịch vụ hay chết hẳn.
4. **Fallback**: quyết định trước là khi thiếu thì hiện gì. Danh sách bán chạy lưu sẵn vẫn tốt hơn một trang lỗi.

### Câu hỏi phỏng vấn hay gặp

- Vì sao dịch vụ chậm nguy hiểm hơn dịch vụ chết?
- Đặt timeout bao nhiêu là hợp lý, dựa vào đâu? (Bắt đầu từ p99 lúc khỏe, cộng một ít dư, rồi kiểm tra bằng công thức trên.)
- Bulkhead và circuit breaker khác nhau thế nào?
