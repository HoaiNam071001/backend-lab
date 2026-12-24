```go
node := hash(key) % uint64(len(nodes))
```

👉 **80%** key phải dời, trong khi máy mới chỉ cần 20%. Trong đó 60.035 trên 100.000 key bị dời **giữa các máy cũ với nhau**.

Thử đổi **Số máy ban đầu** thành 9: thêm máy thứ 10 phải dời **90%**. Cụm càng lớn càng tệ.

Điểm cộng duy nhất: chia rất đều.
