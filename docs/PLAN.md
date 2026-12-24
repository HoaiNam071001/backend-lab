# Kế hoạch

File này được sinh tự động từ `docs/topics.txt`. Đừng sửa tay, chạy `make gen`.

Tiến độ: **1/55** chủ đề xong. Đã soạn sẵn bài học: **55/55**.

Đổi trạng thái bằng cách sửa dòng `<!-- status: todo|doing|done -->` ở đầu README của chủ đề. Dòng `<!-- prepared: yes -->` (cột **Bài soạn**) nghĩa là đã có sẵn thí nghiệm và bài học, không liên quan tới việc bạn đã học hay chưa.

## Thứ tự nên làm trước

`05` isolation level, `06` deadlock, `12` race condition, `13` lock bi quan và lạc quan, `19` idempotency key, `23` outbox, `31` cache stampede. Đây là bộ hay gặp nhất khi phỏng vấn backend và hay gây lỗi thật nhất ở production.

Cột **Cần** là thứ phải có để chạy bài: `go` nghĩa là chỉ cần Go, không cần Docker. 🐳 là cần chạy dịch vụ bằng Docker (`make up`).

Cột **Sự cố thật** trỏ tới postmortem đã công bố, xem [CASE_STUDIES.md](CASE_STUDIES.md). Công nghệ nên học: [TECH.md](TECH.md).

## Database sâu

| | # | Chủ đề | Mức | Cần | Bài soạn | Trạng thái | Sự cố thật |
|---|---|---|---|---|---|---|---|
| [ ] | 01 | [Connection pool cạn](../topics/01-pool-exhaustion/README.md) | medium | 🐳 `postgres` `k6` | 📘 đã soạn | todo |  |
| [ ] | 02 | [Đọc EXPLAIN ANALYZE và index](../topics/02-explain-analyze-index/README.md) | medium | 🐳 `postgres` | 📘 đã soạn | todo |  |
| [ ] | 03 | [N+1 query](../topics/03-n-plus-one/README.md) | medium | 🐳 `postgres` | 📘 đã soạn | todo |  |
| [ ] | 04 | [Cursor vs offset pagination](../topics/04-cursor-pagination/README.md) | medium | 🐳 `postgres` | 📘 đã soạn | todo |  |
| [ ] | 05 | [Isolation level thực tế](../topics/05-isolation-levels/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | doing |  |
| [ ] | 06 | [Deadlock](../topics/06-deadlock/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | todo |  |
| [ ] | 07 | [MVCC và vacuum](../topics/07-mvcc-vacuum/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | todo | [Sentry 2015](CASE_STUDIES.md#sentry-xid-2015) |
| [ ] | 08 | [Hot row contention](../topics/08-hot-row/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | todo | [Discord 2023](CASE_STUDIES.md#discord-hot-partition-2023) |
| [ ] | 09 | [Job queue bằng SKIP LOCKED](../topics/09-skip-locked-queue/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | todo |  |
| [ ] | 10 | [Migration không downtime](../topics/10-zero-downtime-migration/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | todo | [Cloudflare 2025](CASE_STUDIES.md#cloudflare-bot-config-2025), [Figma 2024](CASE_STUDIES.md#figma-sharding-2024) |
| [ ] | 11 | [Partitioning và archiving](../topics/11-partitioning-archiving/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | todo |  |
| [ ] | 48 | [XID wraparound](../topics/48-xid-wraparound/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | todo | [Sentry 2015](CASE_STUDIES.md#sentry-xid-2015), [Figma 2024](CASE_STUDIES.md#figma-sharding-2024) |
| [ ] | 49 | [Backup và khôi phục (PITR)](../topics/49-backup-restore-pitr/README.md) | medium | `go` | 📘 đã soạn | todo | [GitLab 2017](CASE_STUDIES.md#gitlab-db-2017) |

## Concurrency trong Go

| | # | Chủ đề | Mức | Cần | Bài soạn | Trạng thái | Sự cố thật |
|---|---|---|---|---|---|---|---|
| [x] | 12 | [Race condition](../topics/12-race-condition/README.md) | medium | `go` | 📘 đã soạn | done | [AWS 2025](CASE_STUDIES.md#aws-dynamodb-dns-2025) |
| [ ] | 13 | [Lock bi quan vs lạc quan](../topics/13-pessimistic-vs-optimistic/README.md) | medium | 🐳 `postgres` | 📘 đã soạn | todo |  |
| [ ] | 14 | [Worker pool và backpressure](../topics/14-worker-pool-backpressure/README.md) | medium | `go` | 📘 đã soạn | todo |  |
| [ ] | 15 | [Rò rỉ goroutine](../topics/15-goroutine-leak/README.md) | hard | `go` `pprof` | 📘 đã soạn | todo | [Roblox 2021](CASE_STUDIES.md#roblox-consul-2021) |
| [ ] | 16 | [context xuyên các tầng](../topics/16-context-propagation/README.md) | medium | `go` | 📘 đã soạn | todo |  |
| [ ] | 17 | [sync.Pool, singleflight, errgroup](../topics/17-sync-primitives/README.md) | hard | `go` | 📘 đã soạn | todo | [Roblox 2021](CASE_STUDIES.md#roblox-consul-2021) |
| [ ] | 18 | [Memory model của Go](../topics/18-go-memory-model/README.md) | hard | `go` | 📘 đã soạn | todo |  |

## Độ tin cậy trong hệ thống phân tán

| | # | Chủ đề | Mức | Cần | Bài soạn | Trạng thái | Sự cố thật |
|---|---|---|---|---|---|---|---|
| [ ] | 19 | [Idempotency key](../topics/19-idempotency-key/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | todo | [Stripe 2017](CASE_STUDIES.md#stripe-idempotency-2017) |
| [ ] | 20 | [Retry, backoff, jitter](../topics/20-retry-backoff-jitter/README.md) | medium | `go` | 📘 đã soạn | todo | [Cloudflare 2025](CASE_STUDIES.md#cloudflare-api-retry-2025), [Stripe 2017](CASE_STUDIES.md#stripe-idempotency-2017) |
| [ ] | 21 | [Timeout, circuit breaker, bulkhead](../topics/21-timeout-circuit-breaker/README.md) | medium | `go` | 📘 đã soạn | todo | [Cloudflare 2025](CASE_STUDIES.md#cloudflare-api-retry-2025) |
| [ ] | 22 | [Rate limiter phân tán](../topics/22-distributed-rate-limiter/README.md) | hard | `go` | 📘 đã soạn | todo | [Cloudflare 2025](CASE_STUDIES.md#cloudflare-aws-congestion-2025) |
| [ ] | 23 | [Outbox pattern](../topics/23-outbox-pattern/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | todo |  |
| [ ] | 24 | [Inbox và consumer idempotent](../topics/24-inbox-idempotent-consumer/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | todo |  |
| [ ] | 25 | [Saga](../topics/25-saga/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | todo |  |
| [ ] | 26 | [Two-phase commit](../topics/26-two-phase-commit/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | todo |  |
| [ ] | 27 | [Distributed lock](../topics/27-distributed-lock/README.md) | hard | `go` | 📘 đã soạn | todo | [AWS 2025](CASE_STUDIES.md#aws-dynamodb-dns-2025) |
| [ ] | 28 | [Đối soát dữ liệu](../topics/28-reconciliation/README.md) | medium | 🐳 `postgres` | 📘 đã soạn | todo | [GitHub 2018](CASE_STUDIES.md#github-split-brain-2018) |
| [ ] | 29 | [Kafka: thứ tự và partition](../topics/29-kafka-ordering-partitioning/README.md) | hard | `go` | 📘 đã soạn | todo |  |
| [ ] | 30 | [Exactly-once là gì](../topics/30-exactly-once/README.md) | hard | `go` | 📘 đã soạn | todo |  |
| [ ] | 50 | [Failover và split-brain](../topics/50-failover-split-brain/README.md) | hard | `go` | 📘 đã soạn | todo | [GitHub 2018](CASE_STUDIES.md#github-split-brain-2018) |
| [ ] | 51 | [Rollout cấu hình an toàn](../topics/51-safe-config-rollout/README.md) | hard | `go` | 📘 đã soạn | todo | [Cloudflare 2025](CASE_STUDIES.md#cloudflare-bot-config-2025) |
| [ ] | 53 | [Tiến trình chậm ghi đè dữ liệu mới](../topics/53-stale-writer-generation/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | todo | [AWS 2025](CASE_STUDIES.md#aws-dynamodb-dns-2025) |
| [ ] | 54 | [Load shedding và chống sập dây chuyền](../topics/54-load-shedding/README.md) | hard | `go` | 📘 đã soạn | todo | [AWS 2025](CASE_STUDIES.md#aws-dynamodb-dns-2025), [Cloudflare 2025](CASE_STUDIES.md#cloudflare-api-retry-2025), [Cloudflare 2025](CASE_STUDIES.md#cloudflare-aws-congestion-2025) |

## Cache và hiệu năng

| | # | Chủ đề | Mức | Cần | Bài soạn | Trạng thái | Sự cố thật |
|---|---|---|---|---|---|---|---|
| [ ] | 31 | [Cache stampede](../topics/31-cache-stampede/README.md) | medium | `go` | 📘 đã soạn | todo | [Discord 2023](CASE_STUDIES.md#discord-hot-partition-2023) |
| [ ] | 32 | [Cache invalidation](../topics/32-cache-invalidation/README.md) | hard | `go` | 📘 đã soạn | todo |  |
| [ ] | 33 | [Cache penetration và bloom filter](../topics/33-cache-penetration-bloom/README.md) | medium | `go` | 📘 đã soạn | todo |  |
| [ ] | 34 | [Load test với k6](../topics/34-load-testing-k6/README.md) | medium | `go` | 📘 đã soạn | todo |  |
| [ ] | 35 | [Profiling với pprof](../topics/35-pprof-profiling/README.md) | medium | `go` `pprof` | 📘 đã soạn | todo | [Roblox 2021](CASE_STUDIES.md#roblox-consul-2021) |
| [ ] | 36 | [GC và allocation](../topics/36-gc-allocation/README.md) | hard | `go` `pprof` | 📘 đã soạn | todo |  |
| [ ] | 52 | [Hot key và request coalescing](../topics/52-request-coalescing/README.md) | hard | `go` | 📘 đã soạn | todo | [Discord 2023](CASE_STUDIES.md#discord-hot-partition-2023) |

## Thiết kế hệ thống

| | # | Chủ đề | Mức | Cần | Bài soạn | Trạng thái | Sự cố thật |
|---|---|---|---|---|---|---|---|
| [ ] | 37 | [Ledger bút toán kép](../topics/37-double-entry-ledger/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | todo |  |
| [ ] | 38 | [Event sourcing và CQRS](../topics/38-event-sourcing-cqrs/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | todo |  |
| [ ] | 39 | [Multi-tenancy](../topics/39-multi-tenancy/README.md) | hard | 🐳 `postgres` | 📘 đã soạn | todo |  |
| [ ] | 40 | [Sharding và consistent hashing](../topics/40-sharding-consistent-hashing/README.md) | hard | `go` | 📘 đã soạn | todo | [Discord 2023](CASE_STUDIES.md#discord-hot-partition-2023), [Figma 2024](CASE_STUDIES.md#figma-sharding-2024) |
| [ ] | 41 | [Read replica và replication lag](../topics/41-read-replica-lag/README.md) | hard | `go` | 📘 đã soạn | todo | [GitHub 2018](CASE_STUDIES.md#github-split-brain-2018), [GitLab 2017](CASE_STUDIES.md#gitlab-db-2017) |
| [ ] | 42 | [Tiến hóa API](../topics/42-api-evolution/README.md) | medium | `go` | 📘 đã soạn | todo |  |
| [ ] | 43 | [Tracing với OpenTelemetry](../topics/43-tracing-otel/README.md) | medium | `go` | 📘 đã soạn | todo |  |
| [ ] | 55 | [Monitoring độc lập với hệ thống bị giám sát](../topics/55-independent-observability/README.md) | medium | `go` | 📘 đã soạn | todo | [Roblox 2021](CASE_STUDIES.md#roblox-consul-2021) |

## Bảo mật mức hệ thống

| | # | Chủ đề | Mức | Cần | Bài soạn | Trạng thái | Sự cố thật |
|---|---|---|---|---|---|---|---|
| [ ] | 44 | [Chữ ký request và chống replay](../topics/44-request-signing-replay/README.md) | medium | `go` | 📘 đã soạn | todo |  |
| [ ] | 45 | [Thu hồi token ở quy mô lớn](../topics/45-token-revocation/README.md) | hard | `go` | 📘 đã soạn | todo |  |
| [ ] | 46 | [Envelope encryption](../topics/46-envelope-encryption/README.md) | hard | `go` | 📘 đã soạn | todo |  |
| [ ] | 47 | [Audit log bất biến](../topics/47-audit-log/README.md) | medium | 🐳 `postgres` | 📘 đã soạn | todo |  |

