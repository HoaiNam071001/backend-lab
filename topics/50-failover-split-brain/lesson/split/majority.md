Thêm một quy tắc: A chỉ báo thành công khi **đa số máy đã nhận** được lần ghi đó.

```ini
# Postgres: chờ ít nhất 1 trong 2 bản sao xác nhận
synchronous_standby_names = 'ANY 1 (b, c)'
```

👉 Mất **0**. Có **480 lần ghi bị từ chối**, và 5 giây đầu không ai ghi được.

Bị từ chối khác hẳn với bị mất: khách **biết** là chưa xong, và thử lại.

Vì sao chắc chắn không mất? Ghi cần 2 trên 3 máy, bầu cũng cần 2 trên 3 máy. Hai nhóm 2 người trong 3 người luôn có **ít nhất một người chung**, và người đó nhớ lần ghi.
