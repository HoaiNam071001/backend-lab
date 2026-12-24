Xếp các máy lên một **vòng tròn** theo hash của tên máy. Key rơi vào đâu thì đi theo chiều kim đồng hồ tới máy gần nhất.

```go
i := sort.Search(len(points), func(i int) bool { return points[i].at >= h })
node := points[i%len(points)].node      // qua điểm cuối thì vòng về đầu
```

Thêm một máy thì chỉ **một cung** trên vòng đổi chủ. Không key nào dời giữa hai máy cũ: cột "thừa" về **0**.

👉 Nhưng vẫn sai. 5 điểm rơi ngẫu nhiên trên vòng thì các cung dài ngắn rất khác nhau: xem nhật ký, máy 0 giữ **7,8%**, máy 1 giữ **30,9%**.

Và máy mới lấy hết phần của **một** máy duy nhất, chẳng giúp gì cho ba máy còn lại.
