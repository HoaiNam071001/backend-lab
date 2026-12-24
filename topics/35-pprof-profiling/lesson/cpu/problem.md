Một job đọc log và che số điện thoại khách hàng, chạy qua đêm vẫn chưa xong. Mở code ra:

```go
for i, line := range lines {
    out.WriteString(fmt.Sprintf("[%d] ", i))
    out.WriteString(maskPhone(line))
}
```

Ai cũng từng nghe "`Sprintf` chậm lắm". Vậy sửa `Sprintf` trước nhé?

```timeline
{
  "title": "Sửa theo linh cảm",
  "lanes": ["Bạn", "Code", "Đồng hồ"],
  "mem": {"thời gian chạy": "8 giờ"},
  "steps": [
    {"lane": 0, "kind": "read", "text": "đọc code, nghi Sprintf"},
    {"lane": 1, "kind": "write", "text": "thay Sprintf bằng strconv"},
    {"lane": 2, "kind": "wait", "text": "chạy lại", "set": {"thời gian chạy": "gần như cũ"}, "note": "Chỗ vừa sửa chỉ chiếm vài phần trăm CPU. Sửa hoàn hảo cũng chỉ lấy lại được chừng đó."},
    {"lane": 0, "kind": "fail", "text": "mất một buổi chiều"}
  ],
  "end": {"ok": false, "text": "Tối ưu đúng kỹ thuật, sai chỗ"}
}
```

Giống như đi khám: bác sĩ giỏi đến mấy cũng chụp phim trước khi mổ. **Profile** là tấm phim của chương trình: cứ 10 ms nó chụp lại xem CPU đang chạy hàm nào, chụp đủ nhiều thì biết thời gian đi đâu.
