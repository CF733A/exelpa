package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"exelpa-v2/internal/config"
)

// openTestTx подключается к БД из окружения (та же БД, что поднимает
// docker-compose) и открывает транзакцию, которая всегда откатывается —
// тест не оставляет данных в БД. Если БД недоступна, тест пропускается.
func openTestTx(t *testing.T) pgx.Tx {
	t.Helper()

	cfg, err := config.Load()
	if err != nil {
		t.Skipf("skipping: config not available: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	pool, err := NewPool(ctx, cfg.DSN())
	if err != nil {
		t.Skipf("skipping: cannot create pool: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Skipf("skipping: database not reachable: %v", err)
	}
	t.Cleanup(pool.Close)

	tx, err := pool.Begin(context.Background())
	if err != nil {
		t.Skipf("skipping: cannot begin tx: %v", err)
	}
	t.Cleanup(func() {
		_ = tx.Rollback(context.Background()) //nolint:errcheck // тестовый откат
	})
	return tx
}

// createTestAccount создаёт группу компаний, владельца, банк и счёт внутри
// переданной транзакции, возвращает ID созданного счёта
func createTestAccount(t *testing.T, tx pgx.Tx, isTransit bool) int {
	t.Helper()
	ctx := context.Background()

	var groupID int
	if err := tx.QueryRow(ctx, `INSERT INTO client_groups (name) VALUES ('test group') RETURNING id`).Scan(&groupID); err != nil {
		t.Fatalf("insert client group: %v", err)
	}

	var ownerID int
	if err := tx.QueryRow(ctx, `INSERT INTO owners (first_name, last_name, client_group_id) VALUES ('Test', 'Owner', $1) RETURNING id`, groupID).Scan(&ownerID); err != nil {
		t.Fatalf("insert owner: %v", err)
	}

	var bankID int
	if err := tx.QueryRow(ctx, `INSERT INTO banks (name) VALUES ('Test Bank') RETURNING id`).Scan(&bankID); err != nil {
		t.Fatalf("insert bank: %v", err)
	}

	var accountID int
	if err := tx.QueryRow(ctx, `INSERT INTO accounts (number, owner_id, bank_id, is_transit) VALUES ('40702810000000000001', $1, $2, $3) RETURNING id`, ownerID, bankID, isTransit).Scan(&accountID); err != nil {
		t.Fatalf("insert account: %v", err)
	}

	return accountID
}
