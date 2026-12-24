| Cách | Lộ | Cùng nội dung ra cùng bản mã |
|---|---|---|
| Nonce cố định | 100% | Có |
| Nonce ngẫu nhiên | vài % do trùng hợp | Không |

Cả hai đều giải mã đúng, đều qua mọi test kiểu "mã hóa rồi giải mã phải ra như cũ". Muốn bắt lỗi này thì viết test: mã hóa **hai lần cùng nội dung phải ra khác nhau**.
