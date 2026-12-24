"Chậm thì thêm worker." Từ 16 lên 64:

👉 Vẫn chừng **170 request/giây**. Thứ duy nhất tăng là tổng thời gian chờ: từ 15,6 lên **74 giây**.

Chỗ nghẽn là cái khóa, không phải số người. Thêm người vào một hàng chỉ làm hàng dài hơn. Y hệt chủ đề 01 (thêm request vào pool đã cạn) và 08 (dòng nóng).
