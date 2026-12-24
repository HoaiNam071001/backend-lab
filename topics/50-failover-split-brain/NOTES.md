# Ghi chú: Failover và split-brain

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Từ xa không phân biệt được "chết" với "mất liên lạc". Vội đưa máy khác lên thay thì có hai máy chính cùng nhận ghi, và khi mạng nối lại phải bỏ một bên.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/50-failover-split-brain/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Đứt mạng 43 giây**: mỗi phía 10 lần ghi mỗi giây.

| Cách | Đã báo xong rồi mất | Hai máy chính | Bị từ chối |
| --- | --- | --- | --- |
| B tự lên | 430 | 38 giây | 50 |
| Bầu + tự xuống | 30 | 0 giây | 450 |
| Bầu + đa số xác nhận | 0 | 0 giây | 480 |

Đứt 300 giây thì bản đầu mất 3.000.

**Khi nào thì chuyển**: 24 giờ, mạng rớt 2%.

| Cách | Chuyển oan | Chờ khi chết thật |
| --- | --- | --- |
| Trượt một lần | 1.644 | 1 giây |
| Gọi người dậy | 0 | 20 phút (giả định) |
| 5 lần liền, đa số đồng ý | 0 | 5 giây |

## Cách chọn và vì sao

- Ít nhất 3 máy, bầu theo đa số, máy cũ phải tự xuống.
- Không được mất dữ liệu: sao chép đồng bộ tới đa số.
- Dùng Patroni hoặc dịch vụ có sẵn, đừng tự viết.

## Đánh đổi và giới hạn

- Bài này là mô phỏng viết bằng Go, chạy theo thời gian ảo và hạt giống cố định, nên lần nào cũng ra cùng con số. Chưa dựng ba Postgres thật, cũng chưa dùng Toxiproxy.
- Sao chép đồng bộ làm mỗi lần ghi chậm thêm một vòng mạng.
- Mô phỏng giả định đồng hồ các máy chạy cùng tốc độ. Lệch nhiều thì lease không còn an toàn.

## Tài liệu nên đọc

- https://github.blog/news-insights/company-news/oct21-post-incident-analysis/
- https://www.postgresql.org/docs/16/warm-standby.html#SYNCHRONOUS-REPLICATION
- https://patroni.readthedocs.io/en/latest/

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)
