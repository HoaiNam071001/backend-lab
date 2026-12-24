Giữ tạm mọi span trong bộ nhớ. Trace kết thúc rồi mới quyết định: **lỗi thì giữ**, chậm thì giữ, còn lại giữ 1%. Gọi là **tail sampling**.

👉 Lưu **1,00%** trace, mà có đủ **100 trên 100** trace lỗi.

Cái giá nằm ở cột cuối: **1,6 triệu span** phải đi qua chỗ giữ tạm. Chỗ đó là OpenTelemetry Collector, một dịch vụ bạn phải vận hành. Và mọi span của một trace phải tới **cùng một** collector.
