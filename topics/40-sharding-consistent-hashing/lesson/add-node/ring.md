Mỗi máy đặt **200 điểm** trên vòng thay vì một. Gọi là **virtual node**.

```go
for v := range 200 {
    points = append(points, point{hash(fmt.Sprintf("%s#%d", node, v)), node})
}
```

👉 Dời **20,5%**, máy nặng nhất chỉ hơn trung bình 5%.

200 cung nhỏ cộng lại thì dài ngắn bù cho nhau. Như tung đồng xu: 5 lần dễ ra 4 mặt ngửa, 1.000 lần thì luôn gần một nửa. Máy mới cũng lấy **mỗi máy cũ một ít**.

Máy mạnh gấp đôi? Cho nó 400 điểm.
