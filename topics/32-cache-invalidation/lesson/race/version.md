Mỗi dòng trong database có số phiên bản. Cache nhớ phiên bản lớn nhất từng thấy, và **từ chối bản cũ hơn**:

```lua
-- KEYS[1] là key, ARGV[1] phiên bản, ARGV[2] giá trị
local cu = tonumber(redis.call('HGET', KEYS[1], 'v') or '-1')
if tonumber(ARGV[1]) >= cu then
  redis.call('HSET', KEYS[1], 'v', ARGV[1], 'data', ARGV[2])
end
```

👉 **0 lần** trên 20.000.

Tới trước hay tới sau không còn quan trọng, chỉ có số lớn hơn thắng. Đây chính là fencing token ở chủ đề 27, dùng cho cache.
