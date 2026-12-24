```go
dek := newKey()                        // khóa riêng cho tài liệu này
box := seal(dek, document)
wrapped := kms.Wrap(dek)               // khóa chính chỉ dùng để bọc data key
save(box, wrapped)                     // lưu cạnh nhau, không lưu dek trần
```

Xoay khóa chính:

```go
dek := kms.Unwrap(row.Wrapped)         // mở phong bì bằng khóa cũ
row.Wrapped = kms.Wrap(dek)            // bọc lại bằng khóa mới. Tài liệu không đổi một byte
```

👉 Chỉ đụng tới **62,5 KB** thay vì 125 MB: 2.000 data key, mỗi cái 32 byte.

Tài liệu to bao nhiêu cũng không ảnh hưởng, vì data key luôn dài 32 byte. Và lộ một data key thì chỉ mất **một** tài liệu.

**KMS** (AWS KMS, Google Cloud KMS, Vault...) là dịch vụ giữ khóa chính. Khóa chính **không bao giờ ra khỏi đó**, server chỉ gửi data key tới nhờ bọc hoặc mở.
