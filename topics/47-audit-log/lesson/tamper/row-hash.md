```go
row.Hash = sha256(row.ID, row.Actor, row.Action)
```

👉 **1 trên 4.** Bắt được việc sửa một dòng. Nhưng xóa hẳn cả dòng thì hash của nó cũng đi theo, các dòng còn lại vẫn khớp với chính mình.

Mỗi dòng chỉ biết về bản thân, không biết **hàng xóm** có còn không.
