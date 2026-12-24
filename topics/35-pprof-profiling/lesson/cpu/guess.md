```go
out.WriteString("[" + strconv.Itoa(i) + "] ")   // thay cho fmt.Sprintf
```

👉 `Sprintf` biến mất khỏi profile thật, nhưng tổng thể gần như đứng yên: đo được **0,8 đến 1,3 lần** tùy lần chạy, tức là chìm trong nhiễu.

Vì sao biết trước được kết quả này? Hàm chiếm 8% thời gian, có làm cho nó mất **0 giây** thì chương trình cũng chỉ nhanh hơn:

> 1 / (1 − 0,08) ≈ **1,09 lần**

Đây là **định luật Amdahl**: phần bạn không sửa quyết định trần tăng tốc. Profile cho biết trần đó trước khi bạn viết dòng code nào.
