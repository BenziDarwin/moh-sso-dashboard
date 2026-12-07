package db

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

const observatoryMigrations = "file://../db/surveillance_migrations"

// observatoryMigrationDatabase creates a disposable database whose connection
// pins search_path to the surveillance schema, as the backend's does.
func observatoryMigrationDatabase(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("MOH_OBSERVATORY_SCHEMA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set MOH_OBSERVATORY_SCHEMA_TEST_DATABASE_URL (a role that may create databases) to run Observatory migration tests")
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
	name := "observatory_migration_test_" + uuid.NewString()[:8]
	ctx := context.Background()
	if _, err := admin.ExecContext(ctx, "CREATE DATABASE "+pq.QuoteIdentifier(name)); err != nil {
		t.Fatal(err)
	}
	parsed.Path = "/" + name
	query := parsed.Query()
	query.Set("search_path", "surveillance")
	parsed.RawQuery = query.Encode()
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
	if err := PrepareObservatorySchema(ctx, conn, "surveillance"); err != nil {
		t.Fatal(err)
	}
	return conn
}

// latestObservatoryMigration is the highest version in surveillance_migrations.
func latestObservatoryMigration(t *testing.T) int64 {
	t.Helper()
	files, err := filepath.Glob("../db/surveillance_migrations/*.up.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("no migrations found: %v", err)
	}
	var latest int64
	for _, f := range files {
		v, err := strconv.ParseInt(strings.SplitN(filepath.Base(f), "_", 2)[0], 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		latest = max(latest, v)
	}
	return latest
}

func diagnose(t *testing.T, conn *sql.DB) ObservatoryDiagnosis {
	t.Helper()
	d, err := DiagnoseObservatory(context.Background(), conn, "surveillance")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// A fresh database migrates cleanly, the diagnosis finds nothing, and the
// expected-keys list matches exactly what the migrations create.
func TestExpectedObservatoryKeysMatchMigrations(t *testing.T) {
	conn := observatoryMigrationDatabase(t)
	if err := MigrateDB(conn, observatoryMigrations); err != nil {
		t.Fatal(err)
	}
	d := diagnose(t, conn)
	if d.Problem() || d.Version != latestObservatoryMigration(t) {
		t.Fatalf("fresh database: %+v, want version %d with no problem", d, latestObservatoryMigration(t))
	}
	var created int
	if err := conn.QueryRow(`SELECT count(*) FROM pg_constraint k JOIN pg_class c ON c.oid = k.conrelid
 JOIN pg_namespace n ON n.oid = c.relnamespace
 WHERE n.nspname = 'surveillance' AND k.contype IN ('p','u','f') AND c.relname <> 'schema_migrations'`).Scan(&created); err != nil {
		t.Fatal(err)
	}
	if created != len(expectedObservatoryKeys) {
		t.Fatalf("migrations create %d primary, unique and foreign keys but expectedObservatoryKeys lists %d; update the list",
			created, len(expectedObservatoryKeys))
	}
}

// Tables that already exist with their keys, but without migration history
// (restored from a dump, say), no longer make migration 1 fail.
func TestObservatoryMigrationsTolerateExistingTables(t *testing.T) {
	conn := observatoryMigrationDatabase(t)
	first, err := os.ReadFile("../db/surveillance_migrations/000001_surveillance.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(string(first)); err != nil {
		t.Fatal(err)
	}
	if err := MigrateDB(conn, observatoryMigrations); err != nil {
		t.Fatalf("migrating over existing tables: %v", err)
	}
	if d := diagnose(t, conn); d.Problem() || d.Version != latestObservatoryMigration(t) {
		t.Fatalf("after migrating over existing tables: %+v", d)
	}
	var diseases int
	if err := conn.QueryRow(`SELECT count(*) FROM diseases`).Scan(&diseases); err != nil {
		t.Fatal(err)
	}
	// 14 from the first migration and 8 priority diseases from 000007.
	if diseases != 22 {
		t.Fatalf("seeds ran twice or not at all: %d diseases, want 22", diseases)
	}
}

// Tables copied in without their keys cannot be migrated. The migration fails
// and stays dirty, and the diagnosis names the version and every missing key of
// the tables that exist, without changing anything.
func TestDiagnoseObservatoryReportsMissingKeys(t *testing.T) {
	conn := observatoryMigrationDatabase(t)
	fixture, err := os.ReadFile("testdata/constraintless_observatory.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(string(fixture)); err != nil {
		t.Fatal(err)
	}
	if err := MigrateDB(conn, observatoryMigrations); err == nil {
		t.Fatal("migrating tables without keys succeeded; the fixture no longer exercises the failure")
	}

	d := diagnose(t, conn)
	if !d.Dirty || d.Version != 1 {
		t.Fatalf("diagnosis: version %d dirty=%v, want version 1 dirty", d.Version, d.Dirty)
	}
	for _, want := range []string{
		"regions primary key (id)",
		"surveillance_import_raw_rows primary key (id)",
		"diseases unique (name)",
		"epi_weeks unique (epi_year,epi_week)",
		"facility_weekly_metrics unique (source_record_id)",
		"sub_counties foreign key (district_id) -> districts",
		"weekly_status foreign key (epi_week_id) -> epi_weeks",
	} {
		if !slices.Contains(d.MissingKeys, want) {
			t.Errorf("missing keys do not include %q", want)
		}
	}
	for _, k := range d.MissingKeys {
		if strings.HasPrefix(k, "alerts ") || strings.HasPrefix(k, "geography_replica") {
			t.Errorf("reported %q for a table that does not exist", k)
		}
	}
	// Every expected key of the twelve tables in the fixture: all but alerts (5),
	// the geography replica tables (4) and the 000005/000006 tables (4).
	if want := len(expectedObservatoryKeys) - 13; len(d.MissingKeys) != want {
		t.Errorf("%d missing keys, want %d: %v", len(d.MissingKeys), want, d.MissingKeys)
	}

	// The diagnosis only reads.
	if again := diagnose(t, conn); !slices.Equal(again.MissingKeys, d.MissingKeys) || !again.Dirty {
		t.Fatalf("second diagnosis differs: %+v", again)
	}

	// A key added by hand under another name counts.
	if _, err := conn.Exec(`ALTER TABLE regions ADD CONSTRAINT my_regions_key PRIMARY KEY (id)`); err != nil {
		t.Fatal(err)
	}
	if after := diagnose(t, conn); slices.Contains(after.MissingKeys, "regions primary key (id)") {
		t.Fatal("a primary key with a different name was still reported missing")
	}
}
