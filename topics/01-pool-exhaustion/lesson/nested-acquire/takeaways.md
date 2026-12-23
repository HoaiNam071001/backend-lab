- Trong một transaction, mọi hàm con phải dùng chính `tx` đó.
- Khi review code: thấy `pool.` hoặc `db.` bên trong một hàm đang có `tx` là phải hỏi ngay.
- Viết test với **pool 1 connection**. Hàm nào lén mượn connection thứ hai sẽ treo ngay trong test.
- Quy luật chung của deadlock: ai đó **giữ** một thứ trong lúc **chờ** thứ khác. Bỏ được "giữ trong lúc chờ" là hết deadlock.

**Câu hỏi phỏng vấn:** *"Service treo hoàn toàn khi tải cao, DB không có query nào đang chạy, khởi động lại thì hết một lúc. Nguyên nhân có thể là gì?"*
