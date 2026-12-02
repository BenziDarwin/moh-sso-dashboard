package surveillance

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/moh-sso-dashboard/internal/geography"
	migrate "github.com/moh-sso-dashboard/internal/migrate"
)

// tableImportDatabase creates a disposable database migrated into the
// surveillance schema, the way the backend connects to Observatory.
func tableImportDatabase(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("MOH_OBSERVATORY_SCHEMA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set MOH_OBSERVATORY_SCHEMA_TEST_DATABASE_URL (a role that may create databases) to run source-table import tests")
	}
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	admin, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })
	name := "table_import_test_" + uuid.NewString()[:8]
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
	if err := migrate.PrepareObservatorySchema(ctx, conn, "surveillance"); err != nil {
		t.Fatal(err)
	}
	if err := migrate.MigrateDB(conn, "file://../../db/surveillance_migrations"); err != nil {
		t.Fatal(err)
	}
	mustExec(t, conn, `INSERT INTO regions(name) VALUES('Region A');
INSERT INTO districts(name,region_id) SELECT 'District A',id FROM regions WHERE name='Region A';
INSERT INTO sub_counties(name,district_id) SELECT 'Area A',id FROM districts WHERE name='District A';
INSERT INTO facilities(name,district_id,sub_county_id,region_id) SELECT 'Facility A',d.id,s.id,d.region_id
 FROM districts d JOIN sub_counties s ON s.district_id=d.id WHERE d.name='District A';
CREATE TABLE data (record_id integer, facility varchar(64), region varchar(50), district varchar(50),
 sub_county varchar(50), disease varchar(50), value real, year integer, weeks integer);
CREATE TABLE eidsr (created varchar(50), narrative text, district varchar(50), weeks integer,
 submitted_by varchar(50), disease varchar(50));`)
	return conn
}

func mustExec(t *testing.T, conn *sql.DB, statement string) {
	t.Helper()
	if _, err := conn.Exec(statement); err != nil {
		t.Fatal(err)
	}
}

// writeSource changes a source table and waits until PostgreSQL's statistics
// counters, which the importer checks first, reflect the write.
func writeSource(t *testing.T, conn *sql.DB, statement string) {
	t.Helper()
	activity := func() string {
		var v string
		if err := conn.QueryRow(sourceActivity).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	before := activity()
	mustExec(t, conn, statement)
	for deadline := time.Now().Add(10 * time.Second); activity() == before; {
		if time.Now().After(deadline) {
			t.Fatal("table statistics did not record the write")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func count(t *testing.T, conn *sql.DB, query string) int {
	t.Helper()
	var n int
	if err := conn.QueryRow(query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// importers keeps one importer per database, as the worker does, so the
// geography fingerprint carries over between runs.
var importers = map[*sql.DB]*TableImporter{}

func runImport(t *testing.T, conn *sql.DB) TableImportResult {
	t.Helper()
	if importers[conn] == nil {
		importers[conn] = &TableImporter{DB: conn}
		t.Cleanup(func() { delete(importers, conn) })
	}
	result, err := importers[conn].Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestTableImporterFollowsRepeatedDumps(t *testing.T) {
	conn := tableImportDatabase(t)
	metric := func(where string) float64 {
		var v float64
		if err := conn.QueryRow(`SELECT m.metric_value FROM facility_weekly_metrics m JOIN epi_weeks w ON w.id=m.epi_week_id
 JOIN diseases d ON d.id=m.disease_id WHERE d.name='Measles' AND ` + where).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}

	// First dump: two valid facts, an exact duplicate, an unknown facility and one alert.
	writeSource(t, conn, `INSERT INTO data VALUES
 (1,'Facility A','Region A','District A','Area A','Measles Cases',2,2026,1),
 (1,'Facility A','Region A','District A','Area A','Measles Cases',2,2026,1),
 (2,'Facility A','Region A','District A','Area A','Measles Cases',1500000,2026,2),
 (3,'Facility B','Region A','District A','Area A','Measles Cases',4,2026,1);
INSERT INTO eidsr VALUES ('2026-01-02','Suspected measles','District A',1,NULL,'Measles');`)
	first := runImport(t, conn)
	if first.Staged["data"] != 3 || first.Staged["eidsr"] != 1 {
		t.Fatalf("first run staged %v, want 3 distinct data rows and 1 alert", first.Staged)
	}
	if first.Processed != 3 || first.Held != 1 {
		t.Fatalf("first run processed %d / held %d, want 3 / 1", first.Processed, first.Held)
	}
	if got := count(t, conn, `SELECT count(*) FROM facility_weekly_metrics`); got != 2 {
		t.Fatalf("facts = %d, want 2", got)
	}
	// real values above a million print in exponent form; they must still import.
	if v := metric("w.epi_week=2"); v != 1500000 {
		t.Fatalf("week 2 value = %v, want 1500000", v)
	}
	if got := count(t, conn, `SELECT count(*) FROM alerts`); got != 1 {
		t.Fatalf("alerts = %d, want 1", got)
	}

	// Unchanged table and geography: nothing is staged, retried or reprocessed.
	again := runImport(t, conn)
	if len(again.Staged) != 0 || again.Retried != 0 || again.Processed != 0 {
		t.Fatalf("unchanged run: %+v", again)
	}
	if got := count(t, conn, `SELECT count(*) FROM surveillance_import_raw_rows`); got != 4 {
		t.Fatalf("raw rows = %d after unchanged run, want 4", got)
	}

	// The analysis job truncates and reloads with one corrected value and one new week.
	writeSource(t, conn, `TRUNCATE data; INSERT INTO data VALUES
 (1,'Facility A','Region A','District A','Area A','Measles Cases',5,2026,1),
 (2,'Facility A','Region A','District A','Area A','Measles Cases',1500000,2026,2),
 (3,'Facility B','Region A','District A','Area A','Measles Cases',4,2026,1),
 (4,'Facility A','Region A','District A','Area A','Measles Cases',7,2026,3);`)
	reload := runImport(t, conn)
	if reload.Staged["data"] != 2 {
		t.Fatalf("reload staged %v, want only the corrected and the new row", reload.Staged)
	}
	if v := metric("w.epi_week=1"); v != 5 {
		t.Fatalf("corrected week 1 value = %v, want 5", v)
	}
	if got := count(t, conn, `SELECT count(*) FROM facility_weekly_metrics`); got != 3 {
		t.Fatalf("facts = %d after reload, want 3", got)
	}

	// Registering the unknown facility lets the held row through on the next run.
	mustExec(t, conn, `INSERT INTO facilities(name,district_id,sub_county_id,region_id)
 SELECT 'Facility B',d.id,s.id,d.region_id FROM districts d JOIN sub_counties s ON s.district_id=d.id WHERE d.name='District A'`)
	retry := runImport(t, conn)
	if len(retry.Staged) != 0 || retry.Retried != 1 || retry.Processed != 1 || retry.Held != 0 {
		t.Fatalf("retry run: %+v", retry)
	}
	if got := count(t, conn, `SELECT count(*) FROM facility_weekly_metrics`); got != 4 {
		t.Fatalf("facts = %d after retry, want 4", got)
	}
	if got := count(t, conn, `SELECT count(*) FROM surveillance_import_raw_rows WHERE status='FAILED'`); got != 0 {
		t.Fatalf("held rows = %d, want 0", got)
	}
}

func TestTableImporterSkipsMissingTablesAndConcurrentRuns(t *testing.T) {
	conn := tableImportDatabase(t)
	mustExec(t, conn, `DROP TABLE eidsr`)
	writeSource(t, conn, `INSERT INTO data VALUES (1,'Facility A','Region A','District A','Area A','Measles Cases',2,2026,1)`)

	// Another replica holds the lock: this run must not touch anything.
	holder, err := conn.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := holder.Exec(`SELECT pg_advisory_xact_lock($1)`, tableImportLock); err != nil {
		t.Fatal(err)
	}
	if skipped := runImport(t, conn); !skipped.Skipped {
		t.Fatal("run must skip while another import holds the lock")
	}
	holder.Rollback() //nolint:errcheck

	result := runImport(t, conn)
	if result.Staged["data"] != 1 || result.Processed != 1 {
		t.Fatalf("run without eidsr: %+v", result)
	}
}

func TestTableImporterWaitsForGeographyReplication(t *testing.T) {
	conn := tableImportDatabase(t)
	writeSource(t, conn, `INSERT INTO data VALUES (1,'Facility A','Region A','District A','Area A','Measles Cases',2,2026,1)`)

	// A synchronization in progress holds the shared Observatory write lock.
	sync, err := conn.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sync.Exec(`SELECT pg_advisory_xact_lock($1)`, geography.ObservatoryWriteLock); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	if _, err := (&TableImporter{DB: conn}).Run(ctx); err == nil {
		t.Fatal("import must wait for replication instead of writing alongside it")
	}
	if got := count(t, conn, `SELECT count(*) FROM surveillance_import_raw_rows`); got != 0 {
		t.Fatalf("an import that could not take the lock staged %d rows", got)
	}
	sync.Rollback() //nolint:errcheck

	if result := runImport(t, conn); result.Processed != 1 {
		t.Fatalf("after replication finished: %+v", result)
	}
}
