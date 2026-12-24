Thêm một cột không có giá trị mặc định là việc cực nhẹ: Postgres chỉ sửa danh mục, không đụng tới dòng nào. Vài ms là xong. Vậy sao cả trang web lại đứng?

Vì `ALTER TABLE` cần khóa mạnh nhất, `ACCESS EXCLUSIVE`: không ai được đọc hay ghi bảng trong lúc đó. Đang có người đọc thì nó phải **chờ**. Và người đến sau phải xếp hàng **sau nó**.

```timeline
{
  "title": "Hàng chờ khóa",
  "lanes": ["Báo cáo", "ALTER TABLE", "Người dùng"],
  "mem": {"bảng users": "đang được đọc"},
  "steps": [
    {"lane": 0, "kind": "read", "text": "SELECT dài 1,5 giây"},
    {"lane": 2, "kind": "ok", "text": "SELECT … xong ngay", "note": "Hai người cùng đọc thì không ai chặn ai."},
    {"lane": 1, "kind": "wait", "text": "xin khóa … chờ báo cáo", "set": {"bảng users": "ALTER đang chờ"}},
    {"lane": 2, "kind": "wait", "text": "SELECT … chờ ALTER", "note": "Dù chỉ muốn đọc, người dùng phải đứng sau ALTER trong hàng."},
    {"lane": 2, "kind": "fail", "text": "timeout, trang trắng"},
    {"lane": 0, "kind": "ok", "text": "báo cáo xong", "set": {"bảng users": "ALTER giữ"}},
    {"lane": 1, "kind": "ok", "text": "thêm cột: vài ms", "set": {"bảng users": "bình thường"}}
  ],
  "end": {"ok": false, "text": "Việc vài ms làm cả trang đứng bằng đúng thời gian của báo cáo"}
}
```

Giống xe cứu hỏa chờ một xe tải ra khỏi hầm: xe con phía sau không vượt lên được, dù xe con đi vừa.
