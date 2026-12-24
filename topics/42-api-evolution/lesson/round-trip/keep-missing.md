```go
next := store.Load(id)                  // bắt đầu từ bản đang có
json.NewDecoder(r.Body).Decode(&next)   // chỉ đè lên những trường có trong request
store.Save(id, next)
```

👉 Không ai mất gì. Chỉ đổi **một dòng ở server**, app cũ không cần cập nhật. Đây là cách cứu khi app đã nằm trên máy người dùng.

Go giúp sẵn: `Decode` vào một struct đã có dữ liệu thì trường nào vắng mặt sẽ **giữ nguyên**.

Đổi lại, "không gửi" giờ nghĩa là "giữ nguyên", nên muốn **xóa** thì phải gửi rõ `"emergency_phone": ""`. Ghi điều này vào tài liệu API.

Cẩn thận: đọc rồi ghi như trên là hai bước. Hai request cùng lúc có thể đè nhau, nên cần khóa hoặc số phiên bản (chủ đề 13).
