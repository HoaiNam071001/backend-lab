Mỗi transaction ghi của Postgres được phát một số, gọi là **XID**. Mỗi dòng nhớ số của transaction đã tạo ra nó, và luật rất đơn giản: *số nhỏ hơn tôi là quá khứ, tôi thấy được. Số lớn hơn là tương lai, tôi không thấy.* (Chủ đề 7)

Vấn đề: XID chỉ có **32 bit**, khoảng 4 tỷ số. Hết thì quay lại từ đầu, như đồng hồ công tơ mét. Vì vậy Postgres so sánh trên **vòng tròn**: nửa vòng phía sau là quá khứ, nửa vòng phía trước là tương lai. Mỗi nửa khoảng 2,1 tỷ.

```timeline
{
  "title": "Dòng đứng yên, còn vòng tròn thì quay",
  "lanes": ["Dòng ghi lúc số 100", "Transaction hiện tại"],
  "steps": [
    {"lane": 1, "kind": "read", "text": "số 5.000: thấy dòng 100", "note": "100 nằm ở nửa vòng phía sau."},
    {"lane": 1, "kind": "read", "text": "số 30.000: vẫn thấy"},
    {"lane": 1, "kind": "info", "text": "số 32.869: cách dòng kia hơn nửa vòng"},
    {"lane": 0, "kind": "fail", "text": "giờ bị coi là ở tương lai", "note": "Không ai sửa hay xóa dòng này cả."},
    {"lane": 1, "kind": "fail", "text": "SELECT không thấy nữa"}
  ],
  "end": {"ok": false, "text": "Dữ liệu cũ biến mất vì thời gian trôi qua"}
}
```

Như đồng hồ kim: chỉ nhìn kim thì "10 giờ" là hai tiếng trước hay mười tiếng nữa? Bạn đoán theo chiều gần hơn. Đợi đủ lâu thì đoán sai.

Bài này thu nhỏ XID còn **16 bit** (65.536 số) để bạn thấy trong nháy mắt. Đây là mô phỏng bằng Go, không đụng tới Postgres.
