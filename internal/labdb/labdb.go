// Package labdb là helper dùng chung cho các chủ đề: mở pool Postgres,
// dựng schema tạm cho từng test và dọn sau khi xong.
package labdb

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

func init() {
	// Cho giao diện biết Postgres có dùng được không.
	lab.RegisterProbe("postgres", func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		pool, err := Open(ctx, 1)
		if err != nil {
			return err
		}
		pool.Close()
		return nil
	})
}

// DefaultURL khớp với docker-compose.yml.
const DefaultURL = "postgres://lab:lab@localhost:5432/lab?sslmode=disable"

// URL lấy từ biến môi trường DATABASE_URL, mặc định là DefaultURL.
func URL() string {
	if u := os.Getenv("DATABASE_URL"); u != "" {
		return u
	}
	return DefaultURL
}

// Open mở pool với cấu hình tùy chỉnh. maxConns <= 0 thì dùng mặc định của pgx.
func Open(ctx context.Context, maxConns int32) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(URL())
	if err != nil {
		return nil, err
	}
	if maxConns > 0 {
		cfg.MaxConns = maxConns
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("không kết nối được Postgres (đã chạy make up chưa?): %w", err)
	}
	return pool, nil
}

// Sandbox dựng một schema sạch tên lab_<topic> cho một lần chạy thí nghiệm và mở pool có search_path
// trỏ vào đó, nên các chủ đề không đụng bảng của nhau. tune (có thể nil) chỉnh cấu hình pool trước khi mở.
// Gọi cleanup khi xong để đóng pool và xóa schema.
func Sandbox(ctx context.Context, topic string, maxConns int32, tune func(*pgxpool.Config)) (pool *pgxpool.Pool, cleanup func(), err error) {
	admin, err := Open(ctx, 1)
	if err != nil {
		return nil, nil, err
	}
	schema := "lab_" + topic
	drop := "DROP SCHEMA IF EXISTS " + schema + " CASCADE"
	if _, err := admin.Exec(ctx, drop+"; CREATE SCHEMA "+schema); err != nil {
		admin.Close()
		return nil, nil, fmt.Errorf("tạo schema %s: %w", schema, err)
	}
	dropSchema := func() {
		// Context riêng: ctx của lần chạy có thể đã bị hủy nhưng vẫn phải dọn.
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, _ = admin.Exec(ctx, drop)
		admin.Close()
	}
	cfg, err := pgxpool.ParseConfig(URL())
	if err != nil {
		dropSchema()
		return nil, nil, err
	}
	cfg.MaxConns = maxConns
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	if tune != nil {
		tune(cfg)
	}
	pool, err = pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		dropSchema()
		return nil, nil, err
	}
	return pool, func() { pool.Close(); dropSchema() }, nil
}

// Warm mở sẵn n connection rồi trả lại pool, để thời gian kết nối (vài ms đến vài chục ms mỗi cái)
// không lẫn vào số đo và không làm lệch nhịp các transaction cần chạy cùng lúc.
func Warm(ctx context.Context, pool *pgxpool.Pool, n int) error {
	conns := make([]*pgxpool.Conn, 0, n)
	defer func() {
		for _, c := range conns {
			c.Release()
		}
	}()
	for range n {
		c, err := pool.Acquire(ctx)
		if err != nil {
			return err
		}
		conns = append(conns, c)
	}
	return nil
}

// exclusiveKey là khóa advisory chung cho mọi test cần Postgres.
const exclusiveKey = 7_001_001

// Exclusive chờ tới lượt dùng Postgres một mình, trả về hàm nhả lượt. `go test ./...` chạy nhiều package
// cùng lúc trên một Postgres: transaction của package này chặn VACUUM của package kia và làm lệch số đo.
// Bỏ qua test nếu không có Postgres.
func Exclusive(t testing.TB) (release func()) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 9*time.Minute)
	defer cancel()
	pool, err := Open(ctx, 1)
	if err != nil {
		t.Skipf("bỏ qua: %v", err)
	}
	for {
		// Hỏi lại từng nhịp thay vì pg_advisory_lock: câu lệnh nằm chờ sẽ giữ snapshot, chính nó chặn VACUUM.
		var ok bool
		if err := pool.QueryRow(ctx, "SELECT pg_try_advisory_lock($1)", exclusiveKey).Scan(&ok); err != nil {
			pool.Close()
			t.Fatalf("chờ lượt dùng Postgres: %v", err)
		}
		if ok {
			return pool.Close // đóng connection là nhả khóa
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// TestPool mở pool cho test. Bỏ qua test nếu không có Postgres để `go test ./...`
// vẫn chạy được khi chưa bật docker. Pool tự đóng khi test kết thúc.
func TestPool(t testing.TB, maxConns int32) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	pool, err := Open(ctx, maxConns)
	if err != nil {
		t.Skipf("bỏ qua: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// TestSchema tạo một schema riêng cho test, đặt search_path của pool vào đó
// và xóa schema khi test xong. Dùng để các chủ đề không đụng dữ liệu của nhau.
func TestSchema(t testing.TB, maxConns int32) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	admin := TestPool(t, 1)
	schema := fmt.Sprintf("t_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("tạo schema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
	})

	cfg, err := pgxpool.ParseConfig(URL())
	if err != nil {
		t.Fatal(err)
	}
	if maxConns > 0 {
		cfg.MaxConns = maxConns
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}
