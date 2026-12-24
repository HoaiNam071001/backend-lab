```go
// Chỉ Order retry, vì nó đứng sát chỗ lỗi nhất.
// Gateway và App nhận lỗi thì trả lỗi luôn.
```

👉 Mỗi lần bấm thành đúng **3** lời gọi.

**Vì sao chọn tầng sát chỗ lỗi:** nó biết lỗi đó có tạm thời không, và chỉ phải làm lại phần nhỏ nhất.

Để tầng trên biết không nên thử lại nữa, trả về một lỗi nói rõ điều đó, ví dụ một mã riêng mang nghĩa "đã thử hết cách rồi".

**Giới hạn:** DB hỏng hẳn thì tải vẫn tăng gấp 3, đúng lúc nó yếu nhất.
