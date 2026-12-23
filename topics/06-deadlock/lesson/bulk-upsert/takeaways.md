- Bất cứ chỗ nào ghi **nhiều dòng trong một transaction**, hãy sắp xếp trước.
- Trong Go, thấy `for k := range map` mà bên trong ghi DB là phải để ý.
- Những chỗ khóa ẩn khác: khóa ngoại (`INSERT` bảng con khóa nhẹ dòng cha), trigger, `UPDATE ... WHERE id IN (...)` không có thứ tự.
- Điều tra bằng log server, vì nó có câu SQL của mọi bên tham gia.

**Câu hỏi phỏng vấn:** *"Job ghi thống kê thỉnh thoảng báo deadlock, dù code chỉ có INSERT ON CONFLICT. Vì sao?"*
