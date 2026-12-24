```ini
restore_command = 'cp /backup/wal/%f "%p"'
recovery_target_time = '2026-01-05 14:59:59+07'
recovery_target_action = 'promote'
```

👉 Lấy lại đủ **14.500 đơn**.

Muốn thấy trên **Postgres thật**? Có sẵn script: dựng một Postgres tạm, chụp, thêm dữ liệu, xóa bảng, rồi khôi phục. Nó làm trong thư mục riêng, không đụng tới database của bạn.

```bash
docker compose exec -T -u postgres postgres bash < topics/49-backup-restore-pitr/pitr.sh
```

Kết quả khi chạy thử: chụp lúc có 1.000 đơn, thêm 500, xóa bảng, lấy lại đủ **1.500**.
