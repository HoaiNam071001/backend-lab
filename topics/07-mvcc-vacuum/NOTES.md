# Ghi chú: MVCC và vacuum

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

`UPDATE` ghi bản mới và để lại bản cũ. VACUUM không kịp thì bảng phình. Một transaction mở lâu làm VACUUM chạy đủ mà không dọn được gì.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/07-mvcc-vacuum/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Bảng phình**: 10.000 dòng, sửa cả bảng 20 lượt.

| Cách | Lúc đầu | Lúc cuối | Đọc hết bảng |
| --- | --- | --- | --- |
| Tắt autovacuum | 1.384 KB | 28.656 KB | 1,2 đến 1,4 ms |
| VACUUM đều | 1.384 KB | 2.760 KB | 0,5 ms |
| fillfactor 50 | 2.760 KB | 2.864 KB | 0,6 ms |

VACUUM một lần ở cuối bản đầu: vẫn 28.656 KB.

**Transaction dài**: 5.000 dòng, 30 lượt, mỗi lượt có VACUUM.

| Cách | Dead tuple còn lại | Bảng to gấp | Đọc hết bảng |
| --- | --- | --- | --- |
| Một transaction mở suốt | 150.000 | 31 lần | 3 ms |
| Đọc từng phần | 0 | 2 đến 3 lần | 0,2 đến 0,4 ms |
| Tự ngắt sau 200 ms | 0 | 3 đến 5 lần | 0,3 ms |

## Cách chọn và vì sao

- Giữ autovacuum bật. Bảng nóng thì hạ `autovacuum_vacuum_scale_factor`.
- Đặt `idle_in_transaction_session_timeout` ở mọi database production.
- Bảng bị sửa nhiều ở cột không có index: hạ `fillfactor`.

## Đánh đổi và giới hạn

- Thí nghiệm tắt autovacuum và parallel query cho riêng nó, để số đo không lẫn việc khác.
- Cả bảng nằm trong RAM nên chênh lệch thời gian đọc nhỏ hơn thực tế.
- Chưa làm: `VACUUM FULL`, `pg_repack`.

## Tài liệu nên đọc

- https://www.postgresql.org/docs/16/routine-vacuuming.html
- https://www.postgresql.org/docs/16/storage-hot.html
- https://www.postgresql.org/docs/16/monitoring-stats.html

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
