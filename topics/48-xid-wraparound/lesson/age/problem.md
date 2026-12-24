Trên Postgres thật thì theo dõi bằng một con số: **tuổi** của bảng.

```sql
SELECT age(relfrozenxid) FROM pg_class WHERE relname = 'messages';
```

Nghĩa là: "đã có bao nhiêu số được phát kể từ mốc mà mọi dòng cũ hơn đều chắc chắn đã đóng băng". Như hạn sử dụng đếm ngược: VACUUM freeze thì đặt lại về gần 0, không thì cứ tăng tới 2,1 tỷ.

Cả server dùng chung một bộ đếm. Bảng của bạn **không ai đụng tới** vẫn già đi, vì bảng khác đang ghi.

Kẻ phá đám quen thuộc nhất:

```timeline
{
  "title": "Một transaction bỏ quên cản cả VACUUM",
  "lanes": ["Phiên bỏ quên", "VACUUM", "Các phiên khác"],
  "mem": {"tuổi bảng": 0},
  "steps": [
    {"lane": 0, "kind": "read", "text": "BEGIN, SELECT ...", "note": "Rồi đi ăn trưa."},
    {"lane": 2, "kind": "write", "text": "ghi 10.000 transaction", "set": {"tuổi bảng": 10000}},
    {"lane": 1, "kind": "wait", "text": "chạy, nhưng không dám đi quá ảnh của phiên kia"},
    {"lane": 2, "kind": "write", "text": "ghi thêm 40.000", "set": {"tuổi bảng": 50000}},
    {"lane": 1, "kind": "fail", "text": "chạy xong, tuổi không giảm"}
  ],
  "end": {"ok": false, "text": "VACUUM báo thành công mà không làm được gì"}
}
```

Bài này đốt 50.000 số thật trong Postgres, chia 5 đợt, sau mỗi đợt xem tuổi của một bảng. Số này rất nhỏ so với 2,1 tỷ nên không ảnh hưởng gì tới database của bạn.
