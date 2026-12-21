# Kế hoạch

File này được sinh tự động từ `docs/topics.txt`. Đừng sửa tay, chạy `make gen`.

Tiến độ: **0/47** chủ đề xong.

Đổi trạng thái bằng cách sửa dòng `<!-- status: todo|doing|done -->` ở đầu README của chủ đề.

## Thứ tự nên làm trước

`05` isolation level, `06` deadlock, `12` race condition, `13` lock bi quan và lạc quan, `19` idempotency key, `23` outbox, `31` cache stampede. Đây là bộ hay gặp nhất khi phỏng vấn backend và hay gây lỗi thật nhất ở production.

## Database sâu

| | # | Chủ đề | Mức | Trạng thái |
|---|---|---|---|---|
| [ ] | 01 | [Connection pool cạn](../topics/01-pool-exhaustion/README.md) | medium | todo |
| [ ] | 02 | [Đọc EXPLAIN ANALYZE và index](../topics/02-explain-analyze-index/README.md) | medium | todo |
| [ ] | 03 | [N+1 query](../topics/03-n-plus-one/README.md) | medium | todo |
| [ ] | 04 | [Cursor vs offset pagination](../topics/04-cursor-pagination/README.md) | medium | todo |
| [ ] | 05 | [Isolation level thực tế](../topics/05-isolation-levels/README.md) | hard | doing |
| [ ] | 06 | [Deadlock](../topics/06-deadlock/README.md) | hard | todo |
| [ ] | 07 | [MVCC và vacuum](../topics/07-mvcc-vacuum/README.md) | hard | todo |
| [ ] | 08 | [Hot row contention](../topics/08-hot-row/README.md) | hard | todo |
| [ ] | 09 | [Job queue bằng SKIP LOCKED](../topics/09-skip-locked-queue/README.md) | hard | todo |
| [ ] | 10 | [Migration không downtime](../topics/10-zero-downtime-migration/README.md) | hard | todo |
| [ ] | 11 | [Partitioning và archiving](../topics/11-partitioning-archiving/README.md) | hard | todo |

## Concurrency trong Go

| | # | Chủ đề | Mức | Trạng thái |
|---|---|---|---|---|
| [ ] | 12 | [Race condition](../topics/12-race-condition/README.md) | medium | doing |
| [ ] | 13 | [Lock bi quan vs lạc quan](../topics/13-pessimistic-vs-optimistic/README.md) | medium | todo |
| [ ] | 14 | [Worker pool và backpressure](../topics/14-worker-pool-backpressure/README.md) | medium | todo |
| [ ] | 15 | [Rò rỉ goroutine](../topics/15-goroutine-leak/README.md) | hard | todo |
| [ ] | 16 | [context xuyên các tầng](../topics/16-context-propagation/README.md) | medium | todo |
| [ ] | 17 | [sync.Pool, singleflight, errgroup](../topics/17-sync-primitives/README.md) | hard | todo |
| [ ] | 18 | [Memory model của Go](../topics/18-go-memory-model/README.md) | hard | todo |

## Độ tin cậy trong hệ thống phân tán

| | # | Chủ đề | Mức | Trạng thái |
|---|---|---|---|---|
| [ ] | 19 | [Idempotency key](../topics/19-idempotency-key/README.md) | hard | todo |
| [ ] | 20 | [Retry, backoff, jitter](../topics/20-retry-backoff-jitter/README.md) | medium | todo |
| [ ] | 21 | [Timeout, circuit breaker, bulkhead](../topics/21-timeout-circuit-breaker/README.md) | medium | todo |
| [ ] | 22 | [Rate limiter phân tán](../topics/22-distributed-rate-limiter/README.md) | hard | todo |
| [ ] | 23 | [Outbox pattern](../topics/23-outbox-pattern/README.md) | hard | todo |
| [ ] | 24 | [Inbox và consumer idempotent](../topics/24-inbox-idempotent-consumer/README.md) | hard | todo |
| [ ] | 25 | [Saga](../topics/25-saga/README.md) | hard | todo |
| [ ] | 26 | [Two-phase commit](../topics/26-two-phase-commit/README.md) | hard | todo |
| [ ] | 27 | [Distributed lock](../topics/27-distributed-lock/README.md) | hard | todo |
| [ ] | 28 | [Đối soát dữ liệu](../topics/28-reconciliation/README.md) | medium | todo |
| [ ] | 29 | [Kafka: thứ tự và partition](../topics/29-kafka-ordering-partitioning/README.md) | hard | todo |
| [ ] | 30 | [Exactly-once là gì](../topics/30-exactly-once/README.md) | hard | todo |

## Cache và hiệu năng

| | # | Chủ đề | Mức | Trạng thái |
|---|---|---|---|---|
| [ ] | 31 | [Cache stampede](../topics/31-cache-stampede/README.md) | medium | todo |
| [ ] | 32 | [Cache invalidation](../topics/32-cache-invalidation/README.md) | hard | todo |
| [ ] | 33 | [Cache penetration và bloom filter](../topics/33-cache-penetration-bloom/README.md) | medium | todo |
| [ ] | 34 | [Load test với k6](../topics/34-load-testing-k6/README.md) | medium | todo |
| [ ] | 35 | [Profiling với pprof](../topics/35-pprof-profiling/README.md) | medium | todo |
| [ ] | 36 | [GC và allocation](../topics/36-gc-allocation/README.md) | hard | todo |

## Thiết kế hệ thống

| | # | Chủ đề | Mức | Trạng thái |
|---|---|---|---|---|
| [ ] | 37 | [Ledger bút toán kép](../topics/37-double-entry-ledger/README.md) | hard | todo |
| [ ] | 38 | [Event sourcing và CQRS](../topics/38-event-sourcing-cqrs/README.md) | hard | todo |
| [ ] | 39 | [Multi-tenancy](../topics/39-multi-tenancy/README.md) | hard | todo |
| [ ] | 40 | [Sharding và consistent hashing](../topics/40-sharding-consistent-hashing/README.md) | hard | todo |
| [ ] | 41 | [Read replica và replication lag](../topics/41-read-replica-lag/README.md) | hard | todo |
| [ ] | 42 | [Tiến hóa API](../topics/42-api-evolution/README.md) | medium | todo |
| [ ] | 43 | [Tracing với OpenTelemetry](../topics/43-tracing-otel/README.md) | medium | todo |

## Bảo mật mức hệ thống

| | # | Chủ đề | Mức | Trạng thái |
|---|---|---|---|---|
| [ ] | 44 | [Chữ ký request và chống replay](../topics/44-request-signing-replay/README.md) | medium | todo |
| [ ] | 45 | [Thu hồi token ở quy mô lớn](../topics/45-token-revocation/README.md) | hard | todo |
| [ ] | 46 | [Envelope encryption](../topics/46-envelope-encryption/README.md) | hard | todo |
| [ ] | 47 | [Audit log bất biến](../topics/47-audit-log/README.md) | medium | todo |

