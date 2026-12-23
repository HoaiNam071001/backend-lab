Cả ba bản đều có 1.000 request hết giờ, người dùng thấy **giống hệt nhau**. Khác biệt chỉ nằm ở cột **Goroutine rò rỉ**. Vì vậy test chức năng không bao giờ bắt được lỗi này, phải đo số goroutine.

Đặt **Handler chờ tối đa** = 200 (dài hơn thời gian dịch vụ trả lời): bản lỗi không rò nữa. Lỗi chỉ lộ khi dịch vụ chậm hơn timeout.
