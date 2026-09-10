package postgres

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"exelpa-v2/internal/config"
)

var testGroupSeq atomic.Int64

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

// createTestGroup создаёт группу компаний с уникальным именем (имя группы
// уникально в БД, а тесты фильтров нередко создают несколько групп за один
// прогон) внутри переданной транзакции, возвращает её ID
func createTestGroup(t *testing.T, tx pgx.Tx) int {
	t.Helper()
	name := fmt.Sprintf("test group %d", testGroupSeq.Add(1))
	var groupID int
	if err := tx.QueryRow(context.Background(), `INSERT INTO client_groups (name) VALUES ($1) RETURNING id`, name).Scan(&groupID); err != nil {
		t.Fatalf("insert client group: %v", err)
	}
	return groupID
}

// createTestOwnerInGroup создаёт владельца (компанию) в указанной группе,
// возвращает ID владельца
func createTestOwnerInGroup(t *testing.T, tx pgx.Tx, groupID int) int {
	t.Helper()
	var ownerID int
	if err := tx.QueryRow(context.Background(),
		`INSERT INTO owners (first_name, last_name, client_group_id) VALUES ('Test', 'Owner', $1) RETURNING id`,
		groupID,
	).Scan(&ownerID); err != nil {
		t.Fatalf("insert owner: %v", err)
	}
	return ownerID
}

// createTestBank создаёт банк внутри переданной транзакции, возвращает ID
func createTestBank(t *testing.T, tx pgx.Tx) int {
	t.Helper()
	var bankID int
	if err := tx.QueryRow(context.Background(), `INSERT INTO banks (name) VALUES ('Test Bank') RETURNING id`).Scan(&bankID); err != nil {
		t.Fatalf("insert bank: %v", err)
	}
	return bankID
}

// createTestAccountForOwner создаёт счёт с заданным номером для владельца и
// банка, возвращает ID счёта
func createTestAccountForOwner(t *testing.T, tx pgx.Tx, ownerID, bankID int, isTransit bool, number string) int {
	t.Helper()
	var accountID int
	if err := tx.QueryRow(context.Background(),
		`INSERT INTO accounts (number, owner_id, bank_id, is_transit) VALUES ($1, $2, $3, $4) RETURNING id`,
		number, ownerID, bankID, isTransit,
	).Scan(&accountID); err != nil {
		t.Fatalf("insert account: %v", err)
	}
	return accountID
}
