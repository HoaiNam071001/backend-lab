20.000 request, buffer 64 KB, 8 goroutine:

| Cách | Cấp phát mỗi request | GC chạy | Thời gian | Lẫn dữ liệu |
|---|---|---|---|---|
| Xin mới | 64 KB | 485 lần | 299 ms | Không |
| Pool, quên Reset | gần 0 | 0 | khoảng 1 ms | **Có** |
| Pool, có Reset | gần 0 | 0 | khoảng 1 ms | Không |

Chênh lệch lớn vì trong bài mỗi request gần như chỉ có việc xin buffer. Giảm **Cỡ buffer** xuống 4 KB rồi chạy lại để thấy khoảng cách hẹp dần. Trong một request thật có gọi DB vài ms, phần tiết kiệm này thường không đáng kể.
