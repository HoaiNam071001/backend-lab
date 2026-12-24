Hai goroutine, hai cái cờ. Mỗi bên **bật cờ của mình trước**, rồi mới nhìn cờ của bên kia:

```go
// G1                // G2
x = 1                y = 1
r1 = y               r2 = x
```

Thử nghĩ: có khi nào **cả hai** đều đọc thấy 0? Muốn đọc `y` thấy 0 thì G1 phải đọc trước khi G2 ghi `y`. Lúc đó `x` đã bằng 1 rồi, nên G2 đọc `x` phải thấy 1. Vậy ít nhất một bên phải thấy 1. Lập luận rất chặt chẽ.

Và nó **sai**.

```timeline
{
  "title": "Điều thật sự xảy ra trong CPU",
  "lanes": ["Nhân 1 (G1)", "Nhân 2 (G2)"],
  "mem": {"x trong RAM": 0, "y trong RAM": 0},
  "steps": [
    {"lane": 0, "kind": "write", "text": "x = 1 (ghi vào sổ tay riêng)", "note": "Ghi ra bộ nhớ chung rất chậm, nên CPU ghi tạm vào store buffer của riêng nó rồi đi tiếp."},
    {"lane": 1, "kind": "write", "text": "y = 1 (ghi vào sổ tay riêng)"},
    {"lane": 0, "kind": "read", "text": "đọc y → 0", "note": "Số 1 của y vẫn nằm trong sổ tay của nhân 2, nhân 1 không thấy."},
    {"lane": 1, "kind": "read", "text": "đọc x → 0"},
    {"lane": 0, "kind": "info", "text": "giờ x mới ra bộ nhớ chung", "set": {"x trong RAM": 1}},
    {"lane": 1, "kind": "info", "text": "giờ y mới ra bộ nhớ chung", "set": {"y trong RAM": 1}}
  ],
  "end": {"ok": false, "text": "Cả hai đều thấy 0"}
}
```

Goroutine của bạn không nhìn bộ nhớ theo đúng thứ tự dòng code, trừ khi bạn **yêu cầu** điều đó. Bộ quy tắc "khi nào được đảm bảo" gọi là **memory model**.
