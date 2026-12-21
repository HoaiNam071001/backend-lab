# backend-lab

Phòng thí nghiệm để học backend bằng Go. Mỗi chủ đề là một vấn đề kỹ thuật thật: tái hiện nó bằng code ngây thơ, chứng minh nó sai, rồi sửa và đo sự khác biệt.

Bỏ qua phần cơ bản (REST, CRUD, JWT, Docker...). Chỉ làm những thứ hay gây lỗi ở production và hay bị hỏi khi phỏng vấn senior.

## Bắt đầu

Cần: Go 1.24+, Docker.

```bash
go mod tidy    # lần đầu: tải pgx, tạo go.sum rồi commit go.mod và go.sum
make up        # Postgres 16 + Redis 7
make gen       # sinh thư mục chủ đề và docs/PLAN.md
make test      # chạy test (chủ đề cần DB sẽ tự bỏ qua nếu chưa make up)
make race      # chạy với race detector
make help      # xem mọi lệnh
```

Thêm khi cần: `make up-kafka` (Kafka KRaft), `make up-obs` (Jaeger, UI ở http://localhost:16686).

Kết nối mặc định: `postgres://lab:lab@localhost:5432/lab`, Redis `localhost:6379`. Đổi bằng biến `DATABASE_URL`.

Postgres đã bật sẵn `pg_stat_statements`, `log_lock_waits`, `deadlock_timeout=1s`, log query chậm hơn 200ms. Xem log bằng `docker logs lab-postgres`.

## Kế hoạch

47 chủ đề chia 6 nhóm, xem [docs/PLAN.md](docs/PLAN.md). Danh sách gốc nằm ở [docs/topics.txt](docs/topics.txt); sửa file đó rồi chạy `make gen`.

## Cách làm một chủ đề

1. Mở `topics/NN-ten/README.md`, đổi `<!-- status: todo -->` thành `doing`.
2. Viết `naive/`: bản cố ý ngây thơ.
3. Viết test hoặc script chứng minh nó sai (race, mất cập nhật, treo, chậm...).
4. Viết `solution/`, thử ít nhất hai cách nếu có.
5. Đo trước và sau, ghi số liệu vào `NOTES.md`.
6. Đổi status thành `done`, chạy `make gen`, commit.

Mỗi chủ đề là một thư mục độc lập, import helper dùng chung từ `internal/labdb`.

## Cấu trúc

```
topics/NN-slug/     mỗi chủ đề: README, NOTES, naive/, solution/
internal/labdb/     helper mở pool Postgres, schema tạm cho test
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
./scripts/create-issues.sh             # tạo 47 issue, 6 milestone
```
