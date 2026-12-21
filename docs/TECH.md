# Công nghệ nên học

Xếp theo vấn đề mà công nghệ đó giải quyết, không theo độ phổ biến. Cột **Chủ đề** là nơi dùng nó trong lab. Ưu tiên **Cốt lõi** trước; **Nên biết** học khi làm tới chủ đề tương ứng; **Đọc để hiểu** là thứ hiếm khi tự vận hành nhưng phỏng vấn và đọc postmortem hay gặp.

## Database

| Công nghệ | Ưu tiên | Học để làm gì | Chủ đề |
|---|---|---|---|
| PostgreSQL nội bộ: MVCC, WAL, autovacuum, lock, planner | Cốt lõi | Hầu hết lỗi DB ở production đến từ đây (bloat, XID wraparound, lock chờ, plan sai) | 02, 05–11, 48 |
| `pg_stat_statements`, `pg_stat_activity`, `pg_locks`, `EXPLAIN (ANALYZE, BUFFERS)` | Cốt lõi | Tìm query chậm, ai đang giữ khóa, vì sao planner chọn seq scan | 02, 06, 07 |
| PgBouncer | Cốt lõi | Connection pooling phía server; transaction mode và các thứ nó phá (prepared statement, session state) | 01 |
| pgBackRest hoặc wal-g | Cốt lõi | Backup liên tục và PITR; bài học GitLab 2017 | 49 |
| Patroni (dựa trên etcd hoặc Consul) | Nên biết | Failover Postgres tự động, leader election, fencing | 50 |
| Logical replication, Debezium (CDC) | Nên biết | Đẩy thay đổi DB ra Kafka mà không double-write; cách làm outbox ở quy mô lớn | 23, 41 |
| Citus, Vitess | Đọc để hiểu | Sharding có sẵn; so với cách Figma, Notion tự làm | 40 |
| Cassandra, ScyllaDB | Đọc để hiểu | Partition key, hot partition, quorum; bài học Discord | 08, 52 |
| ClickHouse | Đọc để hiểu | DB phân tích cột; nguồn gốc sự cố Cloudflare 11/2025 | 51 |

## Cache và lưu trữ tạm

| Công nghệ | Ưu tiên | Học để làm gì | Chủ đề |
|---|---|---|---|
| Redis: kiểu dữ liệu, TTL, Lua script, pipeline | Cốt lõi | Cache, rate limit, lock, idempotency store | 19, 22, 27, 31–33 |
| Redis Cluster, Sentinel, chính sách eviction | Nên biết | Hiểu khi nào mất key, failover của Redis | 27, 31 |
| `golang.org/x/sync/singleflight` | Cốt lõi | Gộp request trùng, chống stampede | 17, 31, 52 |

## Messaging và workflow

| Công nghệ | Ưu tiên | Học để làm gì | Chủ đề |
|---|---|---|---|
| Kafka: partition, consumer group, offset, rebalance, idempotent và transactional producer | Cốt lõi | Thứ tự theo key, at-least-once, lag | 23, 24, 29, 30 |
| RabbitMQ hoặc NATS JetStream | Nên biết | Queue với ack/nack, dead letter, so sánh với log của Kafka | 24 |
| Temporal | Nên biết | Saga và workflow dài có retry, timeout, bù trừ mà không tự viết máy trạng thái | 25 |
| Postgres `SKIP LOCKED` (River, Graphile Worker) | Cốt lõi | Job queue không cần thêm hạ tầng | 09 |

## Hệ phân tán và đồng thuận

| Công nghệ | Ưu tiên | Học để làm gì | Chủ đề |
|---|---|---|---|
| Raft (`hashicorp/raft`, etcd) | Nên biết | Leader election, quorum, vì sao 43 giây mất mạng gây split-brain | 27, 50 |
| etcd, Consul | Nên biết | Service discovery, lock phân tán, lease; bài học Roblox | 27, 55 |
| Fencing token, generation number, compare-and-set | Cốt lõi | Chặn tiến trình cũ ghi đè; bài học AWS 10/2025 | 27, 53 |
| Jepsen (đọc báo cáo) | Đọc để hiểu | Cách DB thật vi phạm cam kết nhất quán | 05, 50 |

## Độ tin cậy và kiểm thử lỗi

| Công nghệ | Ưu tiên | Học để làm gì | Chủ đề |
|---|---|---|---|
| Toxiproxy (đã có trong `docker-compose`, `make up-chaos`) | Cốt lõi | Giả lập độ trễ, đứt kết nối, chia cắt mạng giữa service và DB | 20, 21, 50, 54 |
| testcontainers-go | Cốt lõi | Test tích hợp với Postgres, Redis, Kafka thật trong `go test` | mọi chủ đề |
| k6 | Cốt lõi | Load test, đo p95/p99, tìm điểm gãy | 34, 54 |
| Feature flag (OpenFeature), canary, rollout theo phần trăm | Nên biết | Rollout cấu hình và code an toàn; bài học Cloudflare | 51 |
| Chaos Mesh, LitmusChaos | Đọc để hiểu | Chaos engineering trên Kubernetes | 54 |

## Quan sát hệ thống

| Công nghệ | Ưu tiên | Học để làm gì | Chủ đề |
|---|---|---|---|
| `pprof`: CPU, heap, block, mutex, goroutine profile | Cốt lõi | Tìm tranh chấp channel và lock (Roblox), rò rỉ goroutine, cấp phát | 15, 35, 36 |
| `go tool trace` | Nên biết | Xem scheduler, GC, goroutine chờ gì theo thời gian | 16, 36 |
| OpenTelemetry + Jaeger (`make up-obs`) | Cốt lõi | Trace xuyên service | 43 |
| Prometheus + Grafana, RED/USE method, SLO và error budget | Cốt lõi | Metrics, cảnh báo dựa trên triệu chứng người dùng | 34, 55 |
| Log có cấu trúc (`log/slog`) và tương quan request ID với trace ID | Cốt lõi | Ghép log với trace khi điều tra | 43 |

## Hạ tầng

| Công nghệ | Ưu tiên | Học để làm gì | Chủ đề |
|---|---|---|---|
| Kubernetes: probe, resource limit, rolling update, PodDisruptionBudget | Nên biết | Hiểu vì sao service bị kill, deploy làm rớt request | 54 |
| Envoy hoặc service mesh | Đọc để hiểu | Retry, timeout, circuit breaker ở tầng hạ tầng thay vì trong code | 20, 21 |
| gRPC: deadline propagation, retry policy | Nên biết | Context và timeout xuyên service | 16, 21 |
| DNS: TTL, cache, phân giải trong cluster | Nên biết | Rất nhiều sự cố lớn bắt đầu từ DNS (AWS 10/2025) | 53 |

## Đọc thêm

- *Designing Data-Intensive Applications* (Martin Kleppmann): nền tảng cho hầu hết chủ đề nhóm DB và độ tin cậy.
- *Site Reliability Engineering* và *The Site Reliability Workbook* (Google, đọc miễn phí trên sre.google): SLO, quá tải, sập dây chuyền.
- *Database Internals* (Alex Petrov): B-tree, LSM, replication, đồng thuận.
- Tài liệu chính thức của PostgreSQL, các chương Concurrency Control, Routine Vacuuming, WAL.
- Postmortem thật: xem [CASE_STUDIES.md](CASE_STUDIES.md).

## Công cụ hỗ trợ quản lý và debug

Repo đã có sẵn `.vscode/extensions.json` (VS Code gợi ý cài extension khi mở repo), `.vscode/launch.json` (debug `labui` và test bằng Delve) và `.golangci.yml`.

### Bộ tối thiểu

VS Code (extension Go) hoặc GoLand, Delve, DBeaver hoặc pgcli, explain.dalibo.com, RedisInsight, Bruno, k6, lazydocker, golangci-lint.

### Editor và debug Go

| Công cụ | Dùng để | Chủ đề |
|---|---|---|
| VS Code + extension Go, hoặc GoLand | gopls, chạy test từng hàm, coverage, refactor | mọi chủ đề |
| Delve (`dlv debug`, `dlv test`, `dlv attach`) | Breakpoint, breakpoint có điều kiện, xem từng goroutine | 12–18 |
| `go tool pprof -http=:0` | Flame graph CPU, heap, mutex, block | 35, 36 |
| `go tool trace` | Goroutine chờ gì, GC dừng bao lâu | 16, 36 |
| `go test -race`, `goleak`, `benchstat` | Bắt data race, rò rỉ goroutine, so sánh benchmark có ý nghĩa thống kê | 12, 15, 13 |
| `golangci-lint` | Gom linter (errcheck, gosec, bodyclose, sqlclosecheck...) | mọi chủ đề |
| `air` | Tự build lại và chạy khi sửa code | |

### Database

| Công cụ | Dùng để | Chủ đề |
|---|---|---|
| DBeaver (miễn phí), DataGrip (trả phí), TablePlus | Client SQL, ER diagram, explain plan dạng cây | |
| `pgcli` | psql có gợi ý và tô màu | |
| explain.dalibo.com (PEV2) | Dán `EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON)` để xem plan trực quan | 02, 03 |
| pgBadger (miễn phí), pganalyze, pgMustard (trả phí) | Phân tích log, query chậm, chờ lock, gợi ý sửa query | 02, 06, 07 |
| Atlas, goose, golang-migrate | Quản lý migration; Atlas cảnh báo migration nguy hiểm | 10 |
| sqlc | Sinh code Go type-safe từ SQL thật | |

### Redis và messaging

| Công cụ | Dùng để |
|---|---|
| RedisInsight | GUI chính thức: key, bộ nhớ, slowlog, profiler |
| `redis-cli --latency`, `MONITOR`, `SLOWLOG GET` | Debug nhanh không cần GUI |
| Redpanda Console, Kafbat UI | Topic, partition, consumer lag, đọc message |
| `kcat` | Produce và consume Kafka từ dòng lệnh |
| RabbitMQ Management UI | Queue, ack, dead letter |

### Gọi và test API

| Công cụ | Dùng để |
|---|---|
| Bruno | Client API lưu request thành file, commit cùng repo |
| Postman, Insomnia | Client API phổ biến |
| VS Code REST Client, file `.http` của JetBrains | Viết request ngay trong editor |
| `httpie`, `curl`, `grpcurl` | Dòng lệnh, gRPC |
| k6, vegeta, `hey`, `wrk` | Load test; vegeta tránh coordinated omission (chủ đề 34) |

### Container và hạ tầng local

| Công cụ | Dùng để |
|---|---|
| Docker Desktop, OrbStack (macOS), Podman | Chạy container |
| lazydocker, ctop | TUI xem container, log, CPU, RAM |
| k9s, Lens, Headlamp | Quản lý Kubernetes |
| dive | Xem từng layer của image để giảm kích thước |

### Quan sát và log

| Công cụ | Dùng để |
|---|---|
| `grafana/otel-lgtm` | Một container có Grafana, Prometheus, Loki, Tempo để thử local |
| Jaeger (`make up-obs`) | Xem trace |
| Sentry (có bản tự host) | Bắt lỗi và stack trace |
| `lnav`, `jq` | Đọc, lọc log nhiều file và log JSON trong terminal |

### Mạng và kiểm thử lỗi

| Công cụ | Dùng để |
|---|---|
| Toxiproxy (`make up-chaos`) | Chèn độ trễ, cắt kết nối, chia cắt mạng |
| mitmproxy | Chặn và xem request HTTP/HTTPS giữa các service |
| Wireshark, `tcpdump` | Soi gói tin khi nghi lỗi kết nối, TLS, DNS |
| `dig`, `curl -v`, `ss`, `lsof` | Kiểm tra DNS, kết nối mở, port, file descriptor bị rò |

### Extension VS Code

Go, Container Tools (Docker), REST Client, SQLTools + driver PostgreSQL, YAML, Even Better TOML, GitLens, Error Lens, Kubernetes, Markdown Preview Mermaid. Danh sách ID nằm trong `.vscode/extensions.json`.
