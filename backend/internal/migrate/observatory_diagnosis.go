package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Observatory tables that were created outside the migrations (for example
// copied in by a data tool) can lack the keys the migrations define. A later
// migration or the importer then fails, the migration history is left dirty,
// and the backend retries forever with only "Dirty database version N" to go
// on. DiagnoseObservatory reports what is wrong instead. It only reads: it never
// clears the dirty flag or alters a table. Recovery is in docs/surveillance-database.md.

type keyKind string

const (
	keyPrimary keyKind = "primary key"
	keyUnique  keyKind = "unique"
	keyForeign keyKind = "foreign key"
)

// observatoryKey is a key the Observatory migrations create. Keys are matched by
// table, kind and columns (and the referenced table for foreign keys), not by
// name, so a key added by hand under another name counts.
type observatoryKey struct {
	table      string
	kind       keyKind
	columns    string // comma-separated, in key order
	references string // foreign keys only
}

func (k observatoryKey) String() string {
	s := fmt.Sprintf("%s %s (%s)", k.table, k.kind, k.columns)
	if k.references != "" {
		s += " -> " + k.references
	}
	return s
}

// expectedObservatoryKeys lists every primary key, unique constraint and foreign
// key that surveillance_migrations create. TestExpectedObservatoryKeysMatchMigrations
// fails when a migration adds or removes one without updating this list.
var expectedObservatoryKeys = []observatoryKey{
	{"alerts", keyPrimary, "id", ""},
	{"alerts", keyUnique, "external_id", ""},
	{"alerts", keyForeign, "disease_id", "diseases"},
	{"alerts", keyForeign, "district_id", "districts"},
	{"alerts", keyForeign, "epi_week_id", "epi_weeks"},
	{"disease_indicators", keyPrimary, "id", ""},
	{"disease_indicators", keyUnique, "disease_id,indicator_id", ""},
	{"disease_indicators", keyForeign, "disease_id", "diseases"},
	{"disease_indicators", keyForeign, "indicator_id", "indicators"},
	{"diseases", keyPrimary, "id", ""},
	{"diseases", keyUnique, "code", ""},
	{"diseases", keyUnique, "name", ""},
	{"districts", keyPrimary, "id", ""},
	{"districts", keyUnique, "name", ""},
	{"districts", keyForeign, "region_id", "regions"},
	{"epi_weeks", keyPrimary, "id", ""},
	{"epi_weeks", keyUnique, "epi_year,epi_week", ""},
	{"facilities", keyPrimary, "id", ""},
	{"facilities", keyUnique, "external_id", ""},
	{"facilities", keyUnique, "name,district_id", ""},
	{"facilities", keyForeign, "district_id", "districts"},
	{"facilities", keyForeign, "region_id", "regions"},
	{"facilities", keyForeign, "sub_county_id", "sub_counties"},
	{"facility_weekly_metrics", keyPrimary, "id", ""},
	{"facility_weekly_metrics", keyUnique, "source_record_id", ""},
	{"facility_weekly_metrics", keyForeign, "disease_id", "diseases"},
	{"facility_weekly_metrics", keyForeign, "epi_week_id", "epi_weeks"},
	{"facility_weekly_metrics", keyForeign, "facility_id", "facilities"},
	{"facility_weekly_metrics", keyForeign, "indicator_id", "indicators"},
	{"geography_replica_identity", keyPrimary, "singleton", ""},
	{"geography_replica_links", keyPrimary, "kind,source_id", ""},
	{"geography_replica_links", keyUnique, "kind,local_id", ""},
	{"geography_replica_origin", keyPrimary, "singleton", ""},
	{"indicators", keyPrimary, "id", ""},
	{"indicators", keyUnique, "code", ""},
	{"indicators", keyUnique, "name", ""},
	{"regions", keyPrimary, "id", ""},
	{"regions", keyUnique, "name", ""},
	{"sub_counties", keyPrimary, "id", ""},
	{"sub_counties", keyUnique, "name,district_id", ""},
	{"sub_counties", keyForeign, "district_id", "districts"},
	{"surveillance_import_batches", keyPrimary, "id", ""},
	{"surveillance_import_raw_rows", keyPrimary, "id", ""},
	{"surveillance_import_raw_rows", keyForeign, "batch_id", "surveillance_import_batches"},
	{"surveillance_source_row_hashes", keyPrimary, "source_table,row_hash", ""},
	{"surveillance_source_row_hashes", keyForeign, "raw_row_id", "surveillance_import_raw_rows"},
	{"surveillance_status_computations", keyPrimary, "epi_week_id", ""},
	{"surveillance_status_computations", keyForeign, "epi_week_id", "epi_weeks"},
	{"weekly_status", keyPrimary, "id", ""},
	{"weekly_status", keyForeign, "disease_id", "diseases"},
	{"weekly_status", keyForeign, "district_id", "districts"},
	{"weekly_status", keyForeign, "epi_week_id", "epi_weeks"},
	{"weekly_status", keyForeign, "indicator_id", "indicators"},
	{"weekly_status", keyForeign, "region_id", "regions"},
	{"weekly_status", keyForeign, "sub_county_id", "sub_counties"},
}

// ObservatoryDiagnosis is what DiagnoseObservatory found.
type ObservatoryDiagnosis struct {
	// Version and Dirty come from schema_migrations; Version is 0 without history.
	Version int64
	Dirty   bool
	// MissingKeys lists, for tables that exist, the keys the migrations define
	// that the table lacks. Tables that do not exist yet are not reported.
	MissingKeys []string
}

// Problem reports whether there is anything for an operator to fix.
func (d ObservatoryDiagnosis) Problem() bool { return d.Dirty || len(d.MissingKeys) > 0 }

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// DiagnoseObservatory inspects the Observatory schema. It returns table and key
// names only, never connection details, so the result is safe to log.
func DiagnoseObservatory(ctx context.Context, q queryer, schema string) (ObservatoryDiagnosis, error) {
	var d ObservatoryDiagnosis
	if !schemaIdentifier.MatchString(schema) {
		return d, fmt.Errorf("invalid observatory schema %q", schema)
	}
	var hasHistory bool
	if err := q.QueryRowContext(ctx, `SELECT to_regclass($1 || '.schema_migrations') IS NOT NULL`, schema).Scan(&hasHistory); err != nil {
		return d, fmt.Errorf("inspect migration history: %w", err)
	}
	if hasHistory {
		// The identifier is validated above.
		err := q.QueryRowContext(ctx, "SELECT version, dirty FROM "+schema+".schema_migrations LIMIT 1").Scan(&d.Version, &d.Dirty)
		if err != nil && err != sql.ErrNoRows {
			return d, fmt.Errorf("read migration history: %w", err)
		}
	}

	tables := map[string]bool{}
	present := map[observatoryKey]bool{}
	rows, err := q.QueryContext(ctx, `SELECT c.relname, k.kind, k.columns, k.refs
FROM pg_class c
JOIN pg_namespace n ON n.oid = c.relnamespace
LEFT JOIN LATERAL (
  -- primary keys and unique constraints or indexes (not partial ones)
  SELECT CASE WHEN i.indisprimary THEN 'p' ELSE 'u' END AS kind,
         (SELECT string_agg(a.attname, ',' ORDER BY x.ord)
            FROM unnest(i.indkey::int2[]) WITH ORDINALITY x(num, ord)
            JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = x.num) AS columns,
         '' AS refs
  FROM pg_index i WHERE i.indrelid = c.oid AND i.indisunique AND i.indpred IS NULL
  UNION ALL
  SELECT 'f',
         (SELECT string_agg(a.attname, ',' ORDER BY x.ord)
            FROM unnest(f.conkey) WITH ORDINALITY x(num, ord)
            JOIN pg_attribute a ON a.attrelid = f.conrelid AND a.attnum = x.num),
         f.confrelid::regclass::text
  FROM pg_constraint f WHERE f.conrelid = c.oid AND f.contype = 'f'
) k ON TRUE
WHERE n.nspname = $1 AND c.relkind IN ('r', 'p')`, schema)
	if err != nil {
		return d, fmt.Errorf("inspect observatory keys: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var table string
		var kind, columns, refs sql.NullString
		if err := rows.Scan(&table, &kind, &columns, &refs); err != nil {
			return d, err
		}
		tables[table] = true
		if !kind.Valid {
			continue
		}
		k := observatoryKey{table: table, columns: columns.String}
		switch kind.String {
		case "p":
			k.kind = keyPrimary
		case "u":
			k.kind = keyUnique
		default:
			k.kind = keyForeign
			// regclass text is schema-qualified only when outside the search_path.
			k.references = strings.TrimPrefix(refs.String, schema+".")
		}
		present[k] = true
		if k.kind == keyPrimary {
			// A primary key also satisfies a unique constraint on the same columns.
			present[observatoryKey{table: table, kind: keyUnique, columns: columns.String}] = true
		}
	}
	if err := rows.Err(); err != nil {
		return d, err
	}
	for _, k := range expectedObservatoryKeys {
		if tables[k.table] && !present[k] {
			d.MissingKeys = append(d.MissingKeys, k.String())
		}
	}
	return d, nil
}
