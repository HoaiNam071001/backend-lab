👉 Không ai bị lỗi, vì mỗi server chỉ có tối đa **một** query đang chạy, nên số query cùng lúc không vượt quá 50. Nhưng p99 của các kênh khác lên **115 ms**, gấp hơn 5 lần.

Đổi **Số server** để thấy mối liên hệ:

| Server | p99 kênh khác |
|---|---|
| 10 | 27 ms |
| 50 | 115 ms |
| 100 | 220 ms |

Đợt tự co giãn thêm máy lúc cao điểm sẽ làm chuyện này **tệ đi**, đúng lúc không cần nhất.
