**JWT** là token tự chứa thông tin, có chữ ký. Server chỉ cần kiểm tra chữ ký, không cần hỏi database. Rất nhanh, và cũng vì vậy mà có rắc rối:

```timeline
{
  "title": "Không hỏi ai thì cũng không ai báo cho biết",
  "lanes": ["Chủ tài khoản", "Kẻ trộm", "Server"],
  "steps": [
    {"lane": 1, "kind": "info", "text": "chép được token"},
    {"lane": 0, "kind": "send", "text": "bấm \"đăng xuất mọi nơi\""},
    {"lane": 2, "kind": "ok", "text": "đã xóa cookie trên máy của bạn"},
    {"lane": 1, "kind": "send", "text": "gửi token đã chép"},
    {"lane": 2, "kind": "fail", "text": "chữ ký đúng, còn hạn: mời vào", "note": "Server không có chỗ nào để biết token này đã bị hủy."}
  ],
  "end": {"ok": false, "text": "Đăng xuất chỉ là đăng xuất trên máy mình"}
}
```

Như vé xem phim: có tem đúng là vào. Muốn hủy một vé đã bán thì phải báo cho người soát vé, mà người soát vé lại không cầm danh sách nào.

Bài này có 500 người, mỗi phút mỗi người gửi một request. Phút 61 có một người bị thu hồi quyền.
