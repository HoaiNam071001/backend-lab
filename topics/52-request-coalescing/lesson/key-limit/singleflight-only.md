```go
group.Do(channelID+"/page-"+page, load)    // key nào cũng là duy nhất
```

👉 Kênh khác chỉ còn khoảng **30%** thành công. `singleflight` không làm gì sai, chỉ là không có gì để gộp.

Kênh nóng cũng chỉ được 30%: mọi người cùng chờ, cùng hết giờ, và database làm việc hết công suất để **phần lớn kết quả bị vứt đi**.
