package integration_test

import (
	"context"
	"errors"
	"net"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
)

const testDatabaseSuffix = "_test"

// testDatabaseName always resolves to a dedicated database so fixtures never reach the store.
func testDatabaseName(storeDB string) string {
	if strings.HasSuffix(storeDB, testDatabaseSuffix) {
		return storeDB
	}
	return storeDB + testDatabaseSuffix
}

func integrationDSN(db string) string {
	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(envOr("POSTGRES_USER", "sneakvault"), envOr("POSTGRES_PASSWORD", "sneakvault_secret")),
		Host:     net.JoinHostPort(envOr("POSTGRES_HOST", ""), envOr("POSTGRES_PORT", "5432")),
		Path:     "/" + db,
		RawQuery: "sslmode=disable",
	}
	return dsn.String()
}

func openIntegrationStore(t *testing.T) *postgres.Store {
	t.Helper()
	if envOr("POSTGRES_HOST", "") == "" {
		t.Skip("POSTGRES_HOST not set; skipping integration test")
	}
	storeDB := envOr("POSTGRES_DB", "sneakvault")
	testDB := testDatabaseName(storeDB)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, integrationDSN(storeDB))
	if err != nil {
		if os.Getenv("CI") == "" {
			t.Skipf("postgres not reachable (%v); run via: docker compose exec backend go test ./tests/integration/...", err)
		}
		t.Fatalf("postgres: %v", err)
	}
	err = ensureTestDatabase(ctx, conn, testDB)
	_ = conn.Close(ctx)
	if err != nil {
		t.Fatalf("prepare test database %s: %v", testDB, err)
	}

	dsn := integrationDSN(testDB)
	if err := postgres.RunMigrations(dsn, findMigrationsPath(t)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	store, err := postgres.New(ctx, dsn)
	if err != nil {
		t.Fatalf("postgres: %v", err)
	}
	// Registered first so it runs after every fixture cleanup.
	t.Cleanup(store.Close)
	return store
}

func ensureTestDatabase(ctx context.Context, conn *pgx.Conn, name string) error {
	var exists bool
	if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, name).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	_, err := conn.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize())
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "42P04" || pgErr.Code == "23505") {
		return nil
	}
	return err
}

type fixtureStmt struct {
	sql  string
	args []any
}

// cleanupFixture must be called before seeding so partial fixtures are removed too.
func cleanupFixture(t *testing.T, store *postgres.Store, stmts ...fixtureStmt) {
	t.Helper()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		for _, stmt := range stmts {
			if _, err := store.Pool().Exec(ctx, stmt.sql, stmt.args...); err != nil {
				t.Errorf("cleanup fixture: %v\nsql=%s", err, stmt.sql)
			}
		}
	})
}

func execFixture(t *testing.T, store *postgres.Store, sql string, args ...any) {
	t.Helper()
	if _, err := store.Pool().Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("fixture: %v\nsql=%s", err, sql)
	}
}

func TestIntegrationStoreIsIsolated(t *testing.T) {
	if got := testDatabaseName("sneakvault"); got != "sneakvault_test" {
		t.Fatalf("testDatabaseName=%q", got)
	}
	store := openIntegrationStore(t)
	var current string
	if err := store.Pool().QueryRow(context.Background(), `SELECT current_database()`).Scan(&current); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(current, testDatabaseSuffix) {
		t.Fatalf("integration tests connected to %q", current)
	}
}
