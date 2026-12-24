#!/usr/bin/env bash
# Khôi phục Postgres thật về một thời điểm. Làm trong một thư mục tạm, không đụng tới database của bạn.
#
#   Trong container:  docker compose exec -T -u postgres postgres bash < topics/49-backup-restore-pitr/pitr.sh
#   Có sẵn Postgres:  bash topics/49-backup-restore-pitr/pitr.sh      (cần initdb, pg_basebackup trong PATH)
set -euo pipefail

command -v initdb >/dev/null || PATH="$PATH:$(ls -d /usr/lib/postgresql/*/bin | tail -1)"
W=$(mktemp -d)
if command -v cygpath >/dev/null; then W=$(cygpath -m "$W"); fi # Windows: Postgres cần đường dẫn dạng C:/...
A=55441 B=55442
stop() {
  for n in main restored; do
    if [ -f "$W/$n/postmaster.pid" ]; then pg_ctl -D "$W/$n" -m immediate -w stop >/dev/null 2>&1 || true; fi
  done
  rm -rf "$W"
}
trap stop EXIT
sql() { psql -h 127.0.0.1 -p "$1" -U lab -d postgres -qAtc "$2" </dev/null; }

echo "1. Dựng một Postgres mới, bật lưu WAL"
mkdir "$W/wal"
initdb -D "$W/main" -U lab -A trust -E UTF8 --locale=C >/dev/null
cat >> "$W/main/postgresql.conf" <<CONF
port = $A
listen_addresses = '127.0.0.1'
unix_socket_directories = ''
archive_mode = on
archive_command = 'cp "%p" "$W/wal/%f"'
CONF
pg_ctl -D "$W/main" -l "$W/main.log" -w start >/dev/null 2>&1 </dev/null
sql $A "CREATE TABLE orders (id serial PRIMARY KEY, at timestamptz DEFAULT clock_timestamp())"
sql $A "INSERT INTO orders SELECT FROM generate_series(1, 1000)"

echo "2. Chụp bản nền, lúc này có $(sql $A 'SELECT count(*) FROM orders') đơn"
pg_basebackup -h 127.0.0.1 -p $A -U lab -D "$W/restored" -X none --checkpoint=fast 2>/dev/null </dev/null

echo "3. Thêm 500 đơn sau khi chụp"
sql $A "INSERT INTO orders SELECT FROM generate_series(1, 500)"
sleep 1
T=$(sql $A "SELECT clock_timestamp()")
sleep 1

echo "4. Lỡ tay DROP TABLE orders. Mốc cần quay về: $T"
sql $A "DROP TABLE orders"
last=$(sql $A "SELECT pg_walfile_name(pg_current_wal_lsn())")
sql $A "SELECT pg_switch_wal()" >/dev/null # đóng file WAL đang ghi dở, để nó cũng được lưu
for _ in $(seq 100); do [ -f "$W/wal/$last" ] && break; sleep 0.1; done
sleep 0.5

echo "5. Khôi phục từ bản nền, chạy lại WAL tới mốc đó"
start=$(date +%s)
cat >> "$W/restored/postgresql.conf" <<CONF
port = $B
archive_mode = off
restore_command = 'cp "$W/wal/%f" "%p"'
recovery_target_time = '$T'
recovery_target_action = 'promote'
CONF
touch "$W/restored/recovery.signal"
pg_ctl -D "$W/restored" -l "$W/restored.log" -w start >/dev/null 2>&1 </dev/null
for _ in $(seq 100); do [ "$(sql $B 'SELECT pg_is_in_recovery()')" = f ] && break; sleep 0.1; done
n=$(sql $B "SELECT count(*) FROM orders")
echo "6. Lấy lại được $n đơn, sau $(($(date +%s) - start)) giây"
if [ "$n" != 1500 ]; then
  echo "SAI: đáng lẽ phải là 1500"
  tail -20 "$W/restored.log"
  exit 1
fi
echo "ĐÚNG: đủ 1500 đơn, kể cả 500 đơn thêm sau lần backup"
