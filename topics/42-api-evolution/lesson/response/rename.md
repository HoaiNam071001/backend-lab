```json
{"id": 1, "total": {"value": 5000000, "currency": "VND"}}
```

👉 120 người thấy đơn hàng **0 đồng**, và **không có lỗi nào** ở bất cứ đâu. Đồ thị lỗi của server phẳng lì.

`json.Unmarshal` gặp trường thiếu thì để giá trị 0, không báo gì. Đây là kiểu hỏng tệ nhất: bạn biết tin từ tổng đài chăm sóc khách hàng.
