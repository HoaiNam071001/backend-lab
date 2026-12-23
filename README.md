# backend-lab

Phòng thí nghiệm để học backend bằng Go. Mỗi chủ đề là một vấn đề kỹ thuật thật: tái hiện nó bằng code ngây thơ, chứng minh nó sai, rồi sửa và đo sự khác biệt.

Bỏ qua phần cơ bản (REST, CRUD, JWT, Docker...). Chỉ làm những thứ hay gây lỗi ở production và hay bị hỏi khi phỏng vấn senior.

## Bắt đầu

Cần: Go 1.25+, Docker.

```bash
go mod tidy    # lần đầu: tải pgx, tạo go.sum rồi commit go.mod và go.sum
make up        # Postgres 16 + Redis 7
make gen       # sinh thư mục chủ đề và docs/PLAN.md
make test      # chạy test (chủ đề cần DB sẽ tự bỏ qua nếu chưa make up)
make race      # chạy với race detector
make help      # xem mọi lệnh
```

Giao diện để chạy từng thí nghiệm và so sánh các cách làm cạnh nhau:

```bash
make web-install   # lần đầu
make ui            # http://127.0.0.1:8080
make dev           # vite dev ở http://localhost:5173, tự reload khi sửa giao diện
```

Thêm khi cần: `make up-kafka` (Kafka KRaft), `make up-obs` (Jaeger, UI ở http://localhost:16686), `make up-chaos` (Toxiproxy: Postgres qua `localhost:25432`, Redis qua `localhost:26379`, API ở `:8474`).

Kết nối mặc định: `postgres://lab:lab@localhost:5432/lab`, Redis `localhost:6379`. Đổi bằng biến `DATABASE_URL`.

Postgres đã bật sẵn `pg_stat_statements`, `log_lock_waits`, `deadlock_timeout=1s`, log query chậm hơn 200ms. Xem log bằng `docker logs lab-postgres`.

## Kế hoạch

55 chủ đề chia 6 nhóm, xem [docs/PLAN.md](docs/PLAN.md). Danh sách gốc nằm ở [docs/topics.txt](docs/topics.txt); sửa file đó rồi chạy `make gen`.

- [docs/CASE_STUDIES.md](docs/CASE_STUDIES.md): sự cố thật đã công bố (AWS, Cloudflare, GitHub, GitLab, Roblox, Discord, Sentry, Stripe, Figma), mỗi sự cố gắn với chủ đề và có bài tập tái hiện thu nhỏ. Nguồn: `docs/cases.txt`.
- [docs/TECH.md](docs/TECH.md): công nghệ nên học, xếp theo vấn đề và mức ưu tiên; cuối file là công cụ quản lý và debug (editor, DB client, RedisInsight, Bruno, k6, pprof...).

Mở repo bằng VS Code sẽ được gợi ý cài extension. `F5` để debug `labui` hoặc test bằng Delve. `make lint` chạy golangci-lint.

## Cách làm một chủ đề

1. Mở `topics/NN-ten/README.md`, đổi `<!-- status: todo -->` thành `doing`.
2. Viết `naive/`: bản cố ý ngây thơ.
3. Viết test hoặc script chứng minh nó sai (race, mất cập nhật, treo, chậm...).
4. Viết `solution/`, thử ít nhất hai cách nếu có.
5. Đo trước và sau, ghi số liệu vào `NOTES.md`.
6. Đổi status thành `done`, chạy `make gen`, commit.

Một số chủ đề đã được soạn sẵn thí nghiệm, bài học và số đo, đánh dấu bằng dòng `<!-- prepared: yes -->` ở đầu README (cột **Bài soạn** trong PLAN.md, nhãn và bộ lọc "Đã soạn" trên giao diện). Dấu này tách khỏi status: bài đã soạn vẫn là `todo` cho tới khi bạn học xong. Với các bài đó, học trên giao diện rồi làm phần "Bạn tự làm" trong README của chủ đề.

Mỗi chủ đề là một thư mục độc lập, import helper dùng chung từ `internal/labdb`.

## Giao diện thí nghiệm

Mỗi chủ đề có thể đăng ký thí nghiệm để chạy và xem trên giao diện: chỉnh tham số, chạy bản naive và các bản sửa, xem bảng so sánh số liệu và log theo thời gian. Xem mẫu: `12-race-condition`, `14-worker-pool-backpressure` (chạy được ngay) và `06-deadlock` (cần `make up`).

Thêm thí nghiệm cho một chủ đề:

1. Tạo `topics/NN-slug/experiment.go`, gọi `lab.Register(&lab.Experiment{...})` trong `init()`. Xem `topics/12-race-condition/experiment.go` làm mẫu.
2. Import package đó (blank import) trong `cmd/labui/main.go`.
3. Mỗi `Variant` có `Kind` là `naive` hoặc `solution`. `Run` trả `lab.Result` với `OK` là bất biến của bài toán còn đúng không, kèm danh sách số liệu.
4. Viết bài học trong `topics/NN-slug/lesson/`, mỗi bước một file markdown: `problem.md` (vấn đề), `invariant.md` (điều phải luôn đúng), `<variant-id>.md` (code rút gọn và giải thích từng cách), `compare.md`, `takeaways.md`. Nhúng bằng `//go:embed lesson` rồi bọc `lab.WithLesson(...)` quanh experiment, xem chủ đề 12.

Giao diện hiện mỗi thí nghiệm thành các bước: Vấn đề → Code lỗi → từng cách sửa → So sánh → Kết luận. Mỗi bước có nút chạy thật.

Server chỉ chạy một thí nghiệm một lúc để số đo không nhiễu nhau.

## Cấu trúc

```
topics/NN-slug/     mỗi chủ đề: README, NOTES, naive/, solution/
internal/lab/       khung thí nghiệm: Experiment, Emitter, registry
internal/labdb/     helper mở pool Postgres, schema tạm cho test
internal/topics/    đọc docs/topics.txt và trạng thái
cmd/labui/          server giao diện (API + SSE)
web/                giao diện React + TypeScript + Vite
scripts/gen/        sinh topics/ và docs/PLAN.md từ docs/topics.txt
scripts/create-issues.sh   tạo issue, label, milestone trên GitHub (chạy một lần)
deploy/postgres/    init.sql
docs/               topics.txt, PLAN.md
```

## Viết test cần DB

```go
func TestSomething(t *testing.T) {
    pool := labdb.TestSchema(t, 10) // schema riêng, tự dọn, tự skip nếu không có DB
    ...
}
```

## Tạo issue trên GitHub

```bash
DRY_RUN=1 ./scripts/create-issues.sh   # xem trước
./scripts/create-issues.sh             # tạo 55 issue, 6 milestone
```
