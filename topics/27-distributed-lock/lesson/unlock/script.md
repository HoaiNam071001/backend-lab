```lua
if redis.call('GET', KEYS[1]) == ARGV[1] then
  return redis.call('DEL', KEYS[1])
end
return 0
```

So và xóa trong **một** lệnh.

👉 **0 lần**, dù A vẫn quá hạn 513 lần.

Tên chủ khóa phải là chuỗi **ngẫu nhiên cho mỗi lần lấy khóa**. Dùng tên server thì hai việc trên cùng một server sẽ mở khóa của nhau.
