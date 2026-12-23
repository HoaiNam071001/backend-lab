Danh sách bài viết xếp mới nhất trước, mỗi trang 20 bài. Cách ai cũng biết:

```sql
SELECT id FROM posts
ORDER BY created_at DESC, id DESC
LIMIT 20 OFFSET 270000;      -- trang 13.501
```

`OFFSET 270000` nghe như "nhảy tới vị trí 270.000". Thật ra DB **đọc 270.000 bài rồi vứt đi**, sau đó mới lấy 20 bài.

Giống như tìm trang 500 của cuốn sách không đánh số trang: bạn phải lật từ đầu và đếm. Lần sau cần trang 501, lại đếm từ đầu.

**Cursor** là cái kẹp sách: nhớ bài cuối cùng đã đọc, lần sau mở đúng chỗ đó đọc tiếp.

**Ai đọc tới trang 13.501?** Người thì hiếm. Nhưng bot tìm kiếm, script đồng bộ, chức năng xuất dữ liệu thì đi hết mọi trang. Đi hết bảng bằng `OFFSET` tốn công theo **bình phương** số dòng.
