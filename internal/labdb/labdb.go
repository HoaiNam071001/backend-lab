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
