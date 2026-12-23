Chạy hai lần với **Số sản phẩm** khác nhau. Lần đo mẫu (20 người, mỗi người 50 đơn, trung vị 3 lần):

| Cách | 1 sản phẩm (tranh cao) | 1.000 sản phẩm (tranh thấp) |
|---|---|---|
| FOR UPDATE | 336 đơn/s | 4.515 đơn/s |
| Version | 352 đơn/s, làm lại 16.210 lần | 5.753 đơn/s, làm lại 14 lần |
| Một câu UPDATE | 4.602 đơn/s | 6.196 đơn/s |

Hai điều đáng chú ý:

1. Khi tranh cao, hai cách **nhanh ngang nhau**. Nhưng cách version đạt được điều đó bằng cách gửi thêm hàng chục nghìn câu SQL vô ích. DB của bạn trả giá, không phải đồng hồ.
2. Khi tranh thấp, cả hai đều tốt. Chọn theo thứ khác: có muốn giữ connection không, code nào dễ hơn.
