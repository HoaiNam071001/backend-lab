```http
GET /orders/1
API-Version: 2025-11
```

```go
if r.Header.Get("API-Version") == "2025-11" {
    writeJSON(w, toV2(order))
    return
}
writeJSON(w, toV1(order))    // không khai báo thì là client cũ
```

👉 Cả 200 người đều đúng, và mỗi bên nhận câu trả lời gọn gàng của mình.

Điểm mấu chốt: **không khai báo thì coi là bản cũ nhất**. App cũ ra đời trước khi có header này, nó không thể tự khai.

Bên trong chỉ giữ **một** kiểu dữ liệu mới, rồi viết hàm chuyển lùi về bản cũ. Đừng chép cả đống code nghiệp vụ thành hai bản.
