# Sự cố thật và bài học

File này được sinh tự động từ `docs/cases.txt`. Đừng sửa tay, chạy `make gen`.

Mỗi sự cố có link postmortem gốc, tóm tắt, các chủ đề liên quan, và một bài tập tái hiện thu nhỏ để làm trong lab. Đọc bản gốc trước, tóm tắt ở đây chỉ để định hướng.

Tìm thêm postmortem:

- [danluu/post-mortems](https://github.com/danluu/post-mortems): danh sách lớn nhất, chia theo loại lỗi
- [postmortems.app](https://postmortems.app): cùng dữ liệu, có phân loại và tìm kiếm
- [Cloudflare blog, thẻ post-mortem](https://blog.cloudflare.com/tag/post-mortem/): postmortem chi tiết, thường ra trong 24 giờ
- [GitHub availability reports](https://github.blog/tag/github-availability-report/): báo cáo hằng tháng
- Bài kỹ thuật của các công ty: Stripe, Discord, Figma, Shopify, Uber, Netflix

| Năm | Công ty | Sự cố | Chủ đề |
|---|---|---|---|
| 2025 | AWS | [Race condition trong tự động hóa DNS của DynamoDB (us-east-1)](#aws-dynamodb-dns-2025) | 53, 12, 54, 27 |
| 2025 | Cloudflare | [File cấu hình Bot Management làm sập proxy toàn cầu](#cloudflare-bot-config-2025) | 51, 10 |
| 2025 | Cloudflare | [Dashboard tự làm quá tải API của chính mình](#cloudflare-api-retry-2025) | 20, 21, 54 |
| 2025 | Cloudflare | [Một khách hàng làm nghẽn đường kết nối tới AWS](#cloudflare-aws-congestion-2025) | 22, 54 |
| 2018 | GitHub | [43 giây mất mạng, 24 giờ suy giảm dịch vụ](#github-split-brain-2018) | 50, 41, 28 |
| 2017 | GitLab | [Xóa nhầm thư mục dữ liệu trên DB primary, backup không dùng được](#gitlab-db-2017) | 49, 41 |
| 2015 | Sentry | [Postgres dừng nhận ghi vì transaction ID wraparound](#sentry-xid-2015) | 48, 07 |
| 2021 | Roblox | [73 giờ ngừng vì Consul streaming và BoltDB](#roblox-consul-2021) | 35, 17, 55, 15 |
| 2023 | Discord | [Hot partition khi lưu hàng nghìn tỷ tin nhắn](#discord-hot-partition-2023) | 08, 52, 40, 31 |
| 2017 | Stripe | [Thiết kế API an toàn khi retry bằng idempotency key](#stripe-idempotency-2017) | 19, 20 |
| 2024 | Figma | [Tự làm horizontal sharding trên Postgres](#figma-sharding-2024) | 40, 10, 48 |

<a id="aws-dynamodb-dns-2025"></a>

## AWS 2025: Race condition trong tự động hóa DNS của DynamoDB (us-east-1)

Postmortem: https://www.infoq.com/news/2025/11/aws-dynamodb-outage-postmortem

Hai tiến trình Enactor cùng áp dụng kế hoạch DNS. Tiến trình chậm áp dụng kế hoạch cũ sau khi bản mới đã chạy, rồi job dọn dẹp xóa kế hoạch đó, để lại bản ghi DNS rỗng cho endpoint DynamoDB. Lỗi lan qua nhiều dịch vụ AWS khác trong khoảng 15 giờ.

**Bài tập tái hiện:** Viết hai worker áp kế hoạch có số thứ tự vào một bảng, cho một worker chậm ngẫu nhiên, thêm job dọn kế hoạch cũ. Chứng minh trạng thái cuối có thể rỗng, rồi sửa bằng generation number và UPDATE ... WHERE generation < $new.

**Chủ đề liên quan:** [53. Tiến trình chậm ghi đè dữ liệu mới](../topics/53-stale-writer-generation/README.md), [12. Race condition](../topics/12-race-condition/README.md), [54. Load shedding và chống sập dây chuyền](../topics/54-load-shedding/README.md), [27. Distributed lock](../topics/27-distributed-lock/README.md)

<a id="cloudflare-bot-config-2025"></a>

## Cloudflare 2025: File cấu hình Bot Management làm sập proxy toàn cầu

Postmortem: https://blog.cloudflare.com/18-november-2025-outage/

Một thay đổi quyền trong ClickHouse làm truy vấn sinh file feature trả thêm dòng trùng. File lớn bất thường được phát tán khắp mạng và làm module Bot Management crash, kéo theo proxy. Cloudflare gọi đây là sự cố tệ nhất kể từ 2019.

**Bài tập tái hiện:** Viết service nạp file cấu hình định kỳ. Cho bộ sinh cấu hình thỉnh thoảng nhân đôi số dòng. Bản naive panic khi vượt giới hạn; bản sửa validate, giữ bản tốt cuối cùng và báo động.

**Chủ đề liên quan:** [51. Rollout cấu hình an toàn](../topics/51-safe-config-rollout/README.md), [10. Migration không downtime](../topics/10-zero-downtime-migration/README.md)

<a id="cloudflare-api-retry-2025"></a>

## Cloudflare 2025: Dashboard tự làm quá tải API của chính mình

Postmortem: https://blog.cloudflare.com/deep-dive-into-cloudflares-sept-12-dashboard-and-api-outage/

Bản dashboard mới có lỗi khiến nó gọi endpoint /organizations nhiều hơn hẳn, kèm retry khi lỗi. Dashboard và API không dùng được hơn một giờ.

**Bài tập tái hiện:** Dựng một API chậm dần theo tải và một client có retry không backoff. Đo request/s khi API bắt đầu lỗi; so sánh với exponential backoff, jitter và retry budget.

**Chủ đề liên quan:** [20. Retry, backoff, jitter](../topics/20-retry-backoff-jitter/README.md), [21. Timeout, circuit breaker, bulkhead](../topics/21-timeout-circuit-breaker/README.md), [54. Load shedding và chống sập dây chuyền](../topics/54-load-shedding/README.md)

<a id="cloudflare-aws-congestion-2025"></a>

## Cloudflare 2025: Một khách hàng làm nghẽn đường kết nối tới AWS

Postmortem: https://blog.cloudflare.com/cloudflare-incident-on-august-21-2025

Một khách hàng gửi lượng request từ AWS us-east-1 tăng gấp đôi tổng traffic từ Cloudflare tới AWS ở Ashburn, gây nghẽn cho mọi người dùng chung đường đó. Rate limiting khách hàng đó giúp giảm nghẽn.

**Bài tập tái hiện:** Một service dùng chung cho nhiều tenant. Cho một tenant spam; đo p99 của tenant khác. Sửa bằng rate limit theo tenant và hàng đợi công bằng.

**Chủ đề liên quan:** [22. Rate limiter phân tán](../topics/22-distributed-rate-limiter/README.md), [54. Load shedding và chống sập dây chuyền](../topics/54-load-shedding/README.md)

<a id="github-split-brain-2018"></a>

## GitHub 2018: 43 giây mất mạng, 24 giờ suy giảm dịch vụ

Postmortem: https://github.blog/2018-10-30-oct21-post-incident-analysis/

Bảo trì mạng làm mất kết nối giữa hai trung tâm dữ liệu 43 giây. Orchestrator (dùng Raft) promote primary MySQL ở bờ Tây. Khi mạng nối lại, hai bên đều có ghi mà bên kia không có nên không failback an toàn được; phải đối soát thủ công.

**Bài tập tái hiện:** Hai Postgres với replication, chèn Toxiproxy ở giữa. Cắt mạng, promote replica, để cả hai nhận ghi. Viết job đối soát tìm bản ghi lệch.

**Chủ đề liên quan:** [50. Failover và split-brain](../topics/50-failover-split-brain/README.md), [41. Read replica và replication lag](../topics/41-read-replica-lag/README.md), [28. Đối soát dữ liệu](../topics/28-reconciliation/README.md)

<a id="gitlab-db-2017"></a>

## GitLab 2017: Xóa nhầm thư mục dữ liệu trên DB primary, backup không dùng được

Postmortem: https://about.gitlab.com/blog/postmortem-of-database-outage-of-january-31/

Spam gây tải và replication lag. Khi cố dựng lại replica, kỹ sư chạy rm -rf trên nhầm máy primary. Lúc khôi phục mới phát hiện các cơ chế backup đều không hoạt động; mất khoảng 6 giờ dữ liệu.

**Bài tập tái hiện:** Dựng WAL archive, xóa dữ liệu, khôi phục PITR về thời điểm ngay trước khi xóa. Viết job hằng ngày restore backup vào DB tạm và chạy kiểm tra.

**Chủ đề liên quan:** [49. Backup và khôi phục (PITR)](../topics/49-backup-restore-pitr/README.md), [41. Read replica và replication lag](../topics/41-read-replica-lag/README.md)

<a id="sentry-xid-2015"></a>

## Sentry 2015: Postgres dừng nhận ghi vì transaction ID wraparound

Postmortem: https://blog.sentry.io/transaction-id-wraparound-in-postgres

Sentry ghi rất nhiều. Autovacuum không freeze kịp các dòng cũ, Postgres tiến gần giới hạn XID và ngừng nhận lệnh để tránh hỏng dữ liệu. Sentry ngừng gần hết một ngày làm việc.

**Bài tập tái hiện:** Giảm autovacuum_freeze_max_age, đốt XID bằng nhiều transaction nhỏ, giữ một transaction mở để chặn vacuum. Theo dõi age(datfrozenxid) và cảnh báo trước ngưỡng.

**Chủ đề liên quan:** [48. XID wraparound](../topics/48-xid-wraparound/README.md), [07. MVCC và vacuum](../topics/07-mvcc-vacuum/README.md)

<a id="roblox-consul-2021"></a>

## Roblox 2021: 73 giờ ngừng vì Consul streaming và BoltDB

Postmortem: https://about.roblox.com/newsroom/2022/01/roblox-return-to-service-10-28-10-31-2021

Bật tính năng streaming mới của Consul dưới tải đọc ghi cao gây tranh chấp nặng (ít Go channel hơn long polling), cộng với vấn đề hiệu năng bệnh lý của BoltDB. Hệ thống monitoring lại phụ thuộc chính Consul nên rất khó chẩn đoán.

**Bài tập tái hiện:** Viết pub/sub dùng một channel chung cho mọi subscriber, so với mỗi subscriber một channel. Dùng pprof block và mutex profile để thấy tranh chấp. Cho dashboard đọc từ chính service đang hỏng và xem nó mù thế nào.

**Chủ đề liên quan:** [35. Profiling với pprof](../topics/35-pprof-profiling/README.md), [17. sync.Pool, singleflight, errgroup](../topics/17-sync-primitives/README.md), [55. Monitoring độc lập với hệ thống bị giám sát](../topics/55-independent-observability/README.md), [15. Rò rỉ goroutine](../topics/15-goroutine-leak/README.md)

<a id="discord-hot-partition-2023"></a>

## Discord 2023: Hot partition khi lưu hàng nghìn tỷ tin nhắn

Postmortem: https://discord.com/blog/how-discord-stores-trillions-of-messages

Tin nhắn được partition theo channel và khoảng thời gian. Khi một server lớn có sự kiện, rất nhiều người đọc cùng partition, làm độ trễ tăng trên cả cluster. Discord chuyển sang ScyllaDB và thêm lớp data service gộp các request trùng.

**Bài tập tái hiện:** Tạo 1.000 goroutine đọc cùng một key qua một service. So sánh số query thật xuống DB khi không gộp, khi dùng singleflight, và khi thêm cache ngắn hạn.

**Chủ đề liên quan:** [08. Hot row contention](../topics/08-hot-row/README.md), [52. Hot key và request coalescing](../topics/52-request-coalescing/README.md), [40. Sharding và consistent hashing](../topics/40-sharding-consistent-hashing/README.md), [31. Cache stampede](../topics/31-cache-stampede/README.md)

<a id="stripe-idempotency-2017"></a>

## Stripe 2017: Thiết kế API an toàn khi retry bằng idempotency key

Postmortem: https://stripe.com/blog/idempotency

Bài học thiết kế, không phải sự cố. Khi kết nối đứt giữa chừng, client không biết server đã thực hiện thao tác chưa. Stripe cho client gửi idempotency key, lưu kết quả lần đầu và trả lại cho các lần retry, kèm backoff để tránh dồn retry.

**Bài tập tái hiện:** Dựng endpoint trừ tiền, cắt kết nối sau khi server đã ghi nhưng trước khi trả lời. Retry không có key gây trừ hai lần; có key thì không.

**Chủ đề liên quan:** [19. Idempotency key](../topics/19-idempotency-key/README.md), [20. Retry, backoff, jitter](../topics/20-retry-backoff-jitter/README.md)

<a id="figma-sharding-2024"></a>

## Figma 2024: Tự làm horizontal sharding trên Postgres

Postmortem: https://www.figma.com/blog/how-figmas-databases-team-lived-to-tell-the-scale/

Database tăng khoảng 100 lần từ 2020. Sau khi tách theo bảng, Figma phải tách dòng trong cùng bảng ra nhiều DB. Họ làm logical sharding trước (định tuyến như đã shard nhưng vẫn một DB), rồi mới tách vật lý, với một proxy phân tích SQL để định tuyến.

**Bài tập tái hiện:** Viết router chọn shard theo shard key, chạy ở chế độ logical (một DB, nhiều schema) rồi chuyển sang hai DB. Đếm query nào không có shard key và phải fan-out.

**Chủ đề liên quan:** [40. Sharding và consistent hashing](../topics/40-sharding-consistent-hashing/README.md), [10. Migration không downtime](../topics/10-zero-downtime-migration/README.md), [48. XID wraparound](../topics/48-xid-wraparound/README.md)

