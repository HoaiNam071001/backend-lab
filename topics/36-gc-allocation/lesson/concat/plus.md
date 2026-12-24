👉 Bấm **Chạy**: xin **513 MB** để tạo file 204 KB, GC phải chạy **206 lần**, mất khoảng 100 ms.

Thử đổi **Số dòng** từ 5.000 thành 10.000. Gấp đôi số dòng nhưng bộ nhớ thành **2.030 MB**, gấp 4. Đây là O(n²): tổng số byte phải chép là 1 + 2 + 3 + ... + n.

Lỗi này trốn rất giỏi: test với 10 dòng thì nhanh, lên production với 30.000 dòng thì treo.
