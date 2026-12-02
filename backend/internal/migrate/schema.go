package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
)

// ErrObservatoryTablesInPublic means Observatory tables were created by an
// older build that relied on the default search_path and still sit in public.
// Migrating the configured schema would build a second, empty copy beside
// them, so initialization stops until an operator moves them.
var ErrObservatoryTablesInPublic = errors.New("observatory tables are in the public schema; move them into the configured schema before enabling surveillance (see docs/surveillance-database.md)")

var schemaIdentifier = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

type queryExecer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// PrepareObservatorySchema makes the configured schema ready for migrations.
//
// An existing schema is used as is, so installations whose role cannot create
// schemas (production) need no extra privilege. A missing schema is created,
// unless the portal's tables are found in public without migration history in
// the target, in which case ErrObservatoryTablesInPublic is returned.
func PrepareObservatorySchema(ctx context.Context, db queryExecer, schema string) error {
	if !schemaIdentifier.MatchString(schema) || schema == "public" {
		return fmt.Errorf("invalid observatory schema %q", schema)
	}
	var schemaExists, targetHistory, publicTables bool
	err := db.QueryRowContext(ctx, `SELECT
  to_regnamespace($1) IS NOT NULL,
  to_regclass($1 || '.schema_migrations') IS NOT NULL,
  to_regclass('public.schema_migrations') IS NOT NULL AND to_regclass('public.facility_weekly_metrics') IS NOT NULL`,
		schema).Scan(&schemaExists, &targetHistory, &publicTables)
	if err != nil {
		return fmt.Errorf("inspect observatory schema: %w", err)
	}
	if !targetHistory && publicTables {
		return ErrObservatoryTablesInPublic
	}
	if schemaExists {
		return nil
	}
	// The identifier is validated above; DDL cannot take it as a parameter.
	if _, err := db.ExecContext(ctx, "CREATE SCHEMA IF NOT EXISTS "+schema); err != nil {
		return fmt.Errorf("create observatory schema %s: %w", schema, err)
	}
	return nil
}
