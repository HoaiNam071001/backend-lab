Có 200 server thì singleflight vẫn là 200 câu. Khi đó dùng một khóa chung trên Redis: ai lấy được khóa thì đi tính, người khác đợi một chút rồi đọc lại cache.

👉 Chỉ **1 câu** cùng lúc.

Khóa phải có hạn, phòng khi người đi tính bị chết. Ở đây hai người cùng tính cũng không sao, nên khóa Redis đơn giản là đủ (chủ đề 27).
