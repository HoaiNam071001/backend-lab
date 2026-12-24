Tháng 1/2017, GitLab xóa nhầm database production. Họ có **năm** cách backup và sao chép. Khi cần tới thì không cái nào chạy đúng như mong đợi: file dump thì rỗng, vì lệnh `pg_dump` sai phiên bản và lỗi trong im lặng suốt một thời gian. Cuối cùng họ dùng một bản chụp mà một kỹ sư tình cờ làm bằng tay 6 giờ trước đó.

```timeline
{
  "title": "Bảng theo dõi toàn màu xanh",
  "lanes": ["Job backup", "Kho lưu", "Bảng theo dõi"],
  "steps": [
    {"lane": 0, "kind": "fail", "text": "pg_dump chết giữa chừng"},
    {"lane": 1, "kind": "write", "text": "lưu một file 0 byte"},
    {"lane": 0, "kind": "info", "text": "mã thoát 0: \"thành công\"", "note": "pg_dump | gzip > file. Mã thoát là của gzip."},
    {"lane": 2, "kind": "ok", "text": "xanh"},
    {"lane": 2, "kind": "info", "text": "xanh, xanh, xanh... 60 đêm"}
  ],
  "end": {"ok": false, "text": "Chỉ biết là hỏng vào ngày cần tới nó"}
}
```

Bài này có 60 đêm backup, trong đó 24 đêm hỏng theo bốn kiểu: file rỗng, thiếu một file WAL ở giữa, mất khóa giải mã, thiếu bảng mới thêm.
