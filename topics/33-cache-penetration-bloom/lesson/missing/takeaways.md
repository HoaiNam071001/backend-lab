### Cần nhớ

- Bloom filter có thể nói nhầm "**có thể có**", nhưng không bao giờ nói nhầm "**không có**".
- Vì vậy nó dùng để **loại bớt**, không dùng để khẳng định.

### Thử cách rẻ hơn trước

1. **Kiểm tra định dạng**: mã sản phẩm là số dương dưới 10 triệu thì `8f3a` bị loại ngay.
2. **Giới hạn số lần 404** theo IP (chủ đề 22). Người thật hiếm khi gặp 20 lần 404 trong một phút.
3. Cache câu "không có" với hạn ngắn.
4. Vẫn chưa đủ thì mới tới bloom filter.

### Bạn đã dùng nó rồi

Cassandra, RocksDB dùng bloom filter để khỏi đọc những file chắc chắn không chứa key. Postgres có extension `bloom`. Redis có lệnh `BF.ADD`, `BF.EXISTS`.

### Câu hỏi phỏng vấn hay gặp

- Phân biệt cache penetration, cache stampede, cache avalanche. (Hỏi thứ không có, một key nóng hết hạn, nhiều key cùng hết hạn.)
- Bloom filter sai theo chiều nào?
