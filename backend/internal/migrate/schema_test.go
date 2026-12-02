package db

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// observatorySchemaDatabase creates a disposable database, because the cases
// below depend on what exists in its public schema.
func observatorySchemaDatabase(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("MOH_OBSERVATORY_SCHEMA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set MOH_OBSERVATORY_SCHEMA_TEST_DATABASE_URL (a role that may create databases) to run Observatory schema tests")
	}
	parsed, err := url.Parse(dsn)
	if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") {
		t.Fatal("MOH_OBSERVATORY_SCHEMA_TEST_DATABASE_URL must be a PostgreSQL URL")
	}
	admin, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })
	name := "observatory_schema_test_" + uuid.NewString()[:8]
	ctx := context.Background()
	if _, err := admin.ExecContext(ctx, "CREATE DATABASE "+pq.QuoteIdentifier(name)); err != nil {
		t.Fatal(err)
	}
	parsed.Path = "/" + name
	conn, err := sql.Open("postgres", parsed.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		conn.Close()
		if _, err := admin.ExecContext(ctx, "DROP DATABASE "+pq.QuoteIdentifier(name)+" WITH (FORCE)"); err != nil {
			t.Error(err)
		}
	})
	return conn
}

func schemaExists(t *testing.T, conn *sql.DB, schema string) bool {
	t.Helper()
	var exists bool
	if err := conn.QueryRow(`SELECT to_regnamespace($1) IS NOT NULL`, schema).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	return exists
}

func TestPrepareObservatorySchema(t *testing.T) {
	ctx := context.Background()

	t.Run("creates a missing schema on a fresh database", func(t *testing.T) {
		conn := observatorySchemaDatabase(t)
		if err := PrepareObservatorySchema(ctx, conn, "surveillance"); err != nil {
			t.Fatal(err)
		}
		if !schemaExists(t, conn, "surveillance") {
			t.Fatal("schema was not created")
		}
		if err := PrepareObservatorySchema(ctx, conn, "surveillance"); err != nil {
			t.Fatalf("second run must be a no-op: %v", err)
		}
	})

	t.Run("refuses when portal tables are still in public", func(t *testing.T) {
		conn := observatorySchemaDatabase(t)
		if _, err := conn.Exec(`CREATE TABLE public.schema_migrations (version bigint); CREATE TABLE public.facility_weekly_metrics (id int)`); err != nil {
			t.Fatal(err)
		}
		err := PrepareObservatorySchema(ctx, conn, "surveillance")
		if !errors.Is(err, ErrObservatoryTablesInPublic) {
			t.Fatalf("expected ErrObservatoryTablesInPublic, got %v", err)
		}
		if schemaExists(t, conn, "surveillance") {
			t.Fatal("an empty schema must not be created beside populated public tables")
		}
	})

	t.Run("uses the target once it holds the migration history", func(t *testing.T) {
		conn := observatorySchemaDatabase(t)
		if _, err := conn.Exec(`CREATE TABLE public.schema_migrations (version bigint); CREATE TABLE public.facility_weekly_metrics (id int);
CREATE SCHEMA surveillance; CREATE TABLE surveillance.schema_migrations (version bigint)`); err != nil {
			t.Fatal(err)
		}
		if err := PrepareObservatorySchema(ctx, conn, "surveillance"); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("ignores unrelated public tables", func(t *testing.T) {
		conn := observatorySchemaDatabase(t)
		// Data-team drops such as public.data must not block the portal.
		if _, err := conn.Exec(`CREATE TABLE public.data (record_id int); CREATE TABLE public.eidsr (created text)`); err != nil {
			t.Fatal(err)
		}
		if err := PrepareObservatorySchema(ctx, conn, "surveillance"); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("rejects unsafe identifiers", func(t *testing.T) {
		for _, schema := range []string{"public", "Surveillance", "a;drop", ""} {
			if err := PrepareObservatorySchema(ctx, nil, schema); err == nil {
				t.Fatalf("%q must be rejected", schema)
			}
		}
	})
}
