package labdb

import (
	"context"
	"testing"
)

func TestSchemaIsolated(t *testing.T) {
	pool := TestSchema(t, 2)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "CREATE TABLE accounts (id int primary key, balance bigint not null)"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO accounts VALUES (1, 100)"); err != nil {
		t.Fatal(err)
	}
	var got int64
	if err := pool.QueryRow(ctx, "SELECT balance FROM accounts WHERE id = 1").Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != 100 {
		t.Fatalf("balance = %d, want 100", got)
	}
}
