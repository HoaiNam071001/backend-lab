```
INCR khach-7:12h05        → trả về số sau khi cộng
EXPIRE khach-7:12h05 60
```

Redis làm từng lệnh một. `INCR` vừa cộng vừa trả kết quả trong **một** lệnh, không ai chen vào giữa được.

👉 Đúng **100** request được qua.

Logic phức tạp hơn một lệnh thì viết **Lua script**: Redis chạy cả đoạn như một lệnh duy nhất.

```lua
local n = redis.call('INCR', KEYS[1])
if n == 1 then redis.call('EXPIRE', KEYS[1], 60) end
return n
```

Gộp cả `EXPIRE` vào script là có lý do: nếu server chết giữa `INCR` và `EXPIRE` thì key sống mãi, khách bị chặn vĩnh viễn.
