```http
PATCH /users/1
{"phone": "0999999999"}
```

👉 Không ai mất gì. Client nói đúng điều nó muốn: **đổi số điện thoại**, không nhắc tới thứ nó không biết.

Hai người sửa hai trường khác nhau cùng lúc cũng không đè nhau, nếu server ghi bằng `UPDATE ... SET phone = $1`.

Nên thiết kế như vậy **từ đầu**. Nhược điểm là app cũ đã phát hành thì không tự đổi sang `PATCH` được.
