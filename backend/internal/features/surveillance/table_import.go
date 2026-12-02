package surveillance

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/moh-sso-dashboard/internal/geography"
	"github.com/rs/zerolog/log"
)

// processSQL normalizes PENDING staged rows of the batches listed in the
// selected_batches temp table. The CSV loader runs the same file.
//
//go:embed sql/process.sql
var processSQL string

// flagsSQL computes weekly disease status (tiles and map colours) from facts
// for the weeks in the target_weeks temp table.
//
//go:embed sql/flags.sql
var flagsSQL string

// FlagRulesVersion identifies the flag rules in flags.sql. Raising it makes
// the importer recompute every week's status with the new rules.
const FlagRulesVersion = 1

// staleWeeks lists weeks with facts whose status was not computed by the
// current rules (never computed, facts changed since, or older rules).
const staleWeeks = `SELECT w.id FROM epi_weeks w
 WHERE EXISTS (SELECT 1 FROM facility_weekly_metrics m WHERE m.epi_week_id = w.id)
   AND NOT EXISTS (SELECT 1 FROM surveillance_status_computations c
                   WHERE c.epi_week_id = w.id AND c.rules_version = $1)`

// tableImportLock serializes imports across backend replicas.
const tableImportLock int64 = 0x5355525654424c // "SURVTBL"

// sourceTable describes an Observatory table that an external analysis job
// keeps rewriting. payload builds the same JSON the CSV loader stages, with
// every value as trimmed text, so process.sql treats both sources alike.
type sourceTable struct {
	name    string
	dataset string
	payload string
}

var sourceTables = []sourceTable{
	{name: "data", dataset: "facility_metrics", payload: `jsonb_build_object(
 'record_id', btrim(s.record_id::text), 'facility', btrim(s.facility::text), 'region', btrim(s.region::text),
 'district', btrim(s.district::text), 'sub_county', btrim(s.sub_county::text), 'disease', btrim(s.disease::text),
 'value', CASE WHEN btrim(s.value::text) ~ '^-?[0-9]+(\.[0-9]+)?([eE][-+]?[0-9]+)?$'
   THEN btrim(s.value::text)::numeric::text ELSE btrim(s.value::text) END,
 'year', btrim(s.year::text), 'weeks', btrim(s.weeks::text))`},
	{name: "eidsr", dataset: "alerts", payload: `jsonb_build_object(
 'created', btrim(s.created::text), 'narrative', btrim(s.narrative::text), 'district', btrim(s.district::text),
 'weeks', btrim(s.weeks::text), 'submitted_by', btrim(s.submitted_by::text), 'disease', btrim(s.disease::text))`},
}

// Rows held only because their location was unknown can succeed after
// geography is registered and synchronized, so they are retried whenever the
// replicated geography changes.
const retryableFailures = `(r.error_message LIKE 'Unknown geography%' OR r.error_message LIKE 'Alert missing%')`

// geographyFingerprint changes when any location a held row could resolve
// against is added, renamed or moved. Only identifying columns are included,
// so routine replication upserts of unchanged rows leave it alone.
const geographyFingerprint = `SELECT md5(concat_ws('|',
 (SELECT string_agg(concat_ws(':', id, name), ',' ORDER BY id) FROM regions),
 (SELECT string_agg(concat_ws(':', id, name, region_id), ',' ORDER BY id) FROM districts),
 (SELECT string_agg(concat_ws(':', id, name, district_id), ',' ORDER BY id) FROM sub_counties),
 (SELECT string_agg(concat_ws(':', id, name, district_id, sub_county_id), ',' ORDER BY id) FROM facilities)))`

// sourceActivity changes whenever rows are written to a source table. The
// statistics counters are cumulative and cheap to read; a reset only costs one
// extra full pass. (A bare TRUNCATE leaves them alone, but adds nothing to import.)
const sourceActivity = `SELECT coalesce(string_agg(concat_ws(':', relname, n_tup_ins, n_tup_upd, n_tup_del), ',' ORDER BY relname), '')
 FROM pg_stat_user_tables WHERE schemaname=current_schema() AND relname IN ('data','eidsr')`

// TableImportResult summarizes one run.
type TableImportResult struct {
	Skipped   bool           // another replica held the import lock
	Staged    map[string]int // new or changed source rows staged, by table
	Retried   int
	Processed int // rows that became PROCESSED in this run
	Held      int // rows of this run that are FAILED and held for review
	// StatusWeeks is how many weeks had their national, region and district
	// status recomputed.
	StatusWeeks int
	// StatusSQLError is set when flags.sql failed and the Go implementation
	// computed the statuses instead.
	StatusSQLError error
}

// TableImporter stages new or changed rows of the source tables and runs the
// normalization in one transaction, so a failed run leaves nothing behind.
type TableImporter struct {
	DB *sql.DB
	// lastGeography is the fingerprint held rows were last retried against, and
	// lastSources the source-table activity last imported. Both are in memory:
	// after a restart the first run does a full pass.
	lastGeography string
	lastSources   string
}

func (t *TableImporter) Run(ctx context.Context) (TableImportResult, error) {
	result := TableImportResult{Staged: map[string]int{}}
	tx, err := t.DB.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after commit

	var locked bool
	if err := tx.QueryRowContext(ctx, `SELECT pg_try_advisory_xact_lock($1)`, tableImportLock).Scan(&locked); err != nil {
		return result, err
	}
	if !locked {
		result.Skipped = true
		return result, nil
	}
	var sourcesNow, geographyNow string
	if err := tx.QueryRowContext(ctx, sourceActivity).Scan(&sourcesNow); err != nil {
		return result, err
	}
	if err := tx.QueryRowContext(ctx, geographyFingerprint).Scan(&geographyNow); err != nil {
		return result, fmt.Errorf("fingerprint geography: %w", err)
	}
	var stale bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (`+staleWeeks+`)`, FlagRulesVersion).Scan(&stale); err != nil {
		return result, fmt.Errorf("find weeks needing status: %w", err)
	}
	if sourcesNow == t.lastSources && geographyNow == t.lastGeography && !stale {
		return result, tx.Commit() // nothing written, no location changed, every week's status is current
	}
	// Do not queue behind an analysis job that is rewriting a table; retry next run.
	if _, err := tx.ExecContext(ctx, `SET LOCAL lock_timeout = '30s'; SET LOCAL work_mem = '128MB';
CREATE TEMP TABLE selected_batches (id uuid PRIMARY KEY) ON COMMIT DROP`); err != nil {
		return result, err
	}
	// Hold geography replication off for this transaction (see ObservatoryWriteLock);
	// a running synchronization finishes within seconds, so wait for it.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, geography.ObservatoryWriteLock); err != nil {
		return result, fmt.Errorf("wait for geography replication: %w", err)
	}

	for _, source := range sourceTables {
		staged, err := stageSourceTable(ctx, tx, source)
		if err != nil {
			return result, fmt.Errorf("stage %s: %w", source.name, err)
		}
		if staged > 0 {
			result.Staged[source.name] = staged
		}
	}

	retry := geographyNow != t.lastGeography
	if retry {
		if err := retryHeld(ctx, tx); err != nil {
			return result, err
		}
	}

	// Snapshot what this run works on, so the outcome is counted per row.
	if _, err := tx.ExecContext(ctx, `CREATE TEMP TABLE run_rows ON COMMIT DROP AS
 SELECT r.id FROM surveillance_import_raw_rows r JOIN selected_batches s ON s.id=r.batch_id WHERE r.status='PENDING'`); err != nil {
		return result, err
	}
	var pending int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM run_rows`).Scan(&pending); err != nil {
		return result, err
	}
	result.Retried = pending
	for _, n := range result.Staged {
		result.Retried -= n
	}
	if pending > 0 {
		if _, err := tx.ExecContext(ctx, processSQL); err != nil {
			return result, fmt.Errorf("process staged rows: %w", err)
		}
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FILTER (WHERE r.status='PROCESSED'), count(*) FILTER (WHERE r.status='FAILED')
 FROM surveillance_import_raw_rows r JOIN run_rows ON run_rows.id=r.id`).Scan(&result.Processed, &result.Held); err != nil {
			return result, err
		}
	}
	if result.StatusWeeks, result.StatusSQLError, err = computeStatuses(ctx, tx); err != nil {
		return result, fmt.Errorf("compute weekly status: %w", err)
	}
	return result, t.commit(tx, sourcesNow, retry, geographyNow)
}

// computeStatuses recomputes the status of every stale week, including weeks
// whose facts came from the CSV loader, which marks them stale the same way.
// flags.sql runs inside a savepoint; if it fails, the savepoint is rolled back
// and the Go implementation computes the same weeks, reported as sqlErr.
func computeStatuses(ctx context.Context, tx *sql.Tx) (weeks int, sqlErr error, err error) {
	// CREATE TABLE AS takes no bind parameters; the version is an integer constant.
	query := strings.Replace(staleWeeks, "$1", strconv.Itoa(FlagRulesVersion), 1)
	if _, err := tx.ExecContext(ctx, `CREATE TEMP TABLE target_weeks ON COMMIT DROP AS `+query); err != nil {
		return 0, nil, err
	}
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM target_weeks`).Scan(&weeks); err != nil {
		return 0, nil, err
	}
	if weeks == 0 {
		return 0, nil, nil
	}
	if _, err := tx.ExecContext(ctx, `SELECT set_config('surveillance.rules_version', $1, true)`, strconv.Itoa(FlagRulesVersion)); err != nil {
		return 0, nil, err
	}
	if _, err := tx.ExecContext(ctx, `SAVEPOINT weekly_status_sql`); err != nil {
		return 0, nil, err
	}
	sqlErr = runFlagsSQL(ctx, tx)
	if sqlErr == nil {
		_, err = tx.ExecContext(ctx, `RELEASE SAVEPOINT weekly_status_sql`)
		return weeks, nil, err
	}
	if ctx.Err() != nil {
		return 0, nil, sqlErr // cancelled, not a rules failure
	}
	if _, err := tx.ExecContext(ctx, `ROLLBACK TO SAVEPOINT weekly_status_sql`); err != nil {
		return 0, nil, fmt.Errorf("roll back failed status SQL (%v): %w", sqlErr, err)
	}
	if err := computeStatusesGo(ctx, tx); err != nil {
		return 0, nil, fmt.Errorf("status SQL failed (%v) and Go fallback failed: %w", sqlErr, err)
	}
	return weeks, sqlErr, nil
}

// runFlagsSQL executes flags.sql; tests replace it to exercise the fallback.
var runFlagsSQL = func(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, flagsSQL)
	return err
}

// commit records what was imported only once the transaction is committed.
func (t *TableImporter) commit(tx *sql.Tx, sources string, retried bool, geography string) error {
	if err := tx.Commit(); err != nil {
		return err
	}
	t.lastSources = sources
	if retried {
		t.lastGeography = geography
	}
	return nil
}

func retryHeld(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, `WITH retried AS (
 UPDATE surveillance_import_raw_rows r SET status='PENDING', error_message=NULL
 FROM surveillance_source_row_hashes h
 WHERE h.raw_row_id=r.id AND r.status='FAILED' AND `+retryableFailures+`
 RETURNING r.batch_id)
INSERT INTO selected_batches(id) SELECT DISTINCT batch_id FROM retried ON CONFLICT DO NOTHING`); err != nil {
		return fmt.Errorf("retry held rows: %w", err)
	}
	return nil
}

// stageSourceTable stages the rows of one source table whose fingerprint has
// not been seen before. A missing table is skipped: the analysis job may not
// have created it yet.
func stageSourceTable(ctx context.Context, tx *sql.Tx, source sourceTable) (int, error) {
	var exists bool
	if err := tx.QueryRowContext(ctx, `SELECT to_regclass($1) IS NOT NULL`, source.name).Scan(&exists); err != nil {
		return 0, err
	}
	if !exists {
		return 0, nil
	}
	// Identifiers are fixed constants above, never input.
	if _, err := tx.ExecContext(ctx, `DROP TABLE IF EXISTS incoming;
CREATE TEMP TABLE incoming ON COMMIT DROP AS
SELECT DISTINCT ON (row_hash) gen_random_uuid() AS raw_id, row_hash, payload
FROM (SELECT md5(p::text) AS row_hash, p AS payload FROM (SELECT `+source.payload+` AS p FROM `+source.name+` s) built) hashed
ORDER BY row_hash`); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM incoming i USING surveillance_source_row_hashes h
 WHERE h.source_table=$1 AND h.row_hash=i.row_hash`, source.name); err != nil {
		return 0, err
	}
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM incoming`).Scan(&count); err != nil {
		return 0, err
	}
	if count == 0 {
		return 0, nil
	}
	batch := uuid.New()
	if _, err := tx.ExecContext(ctx, `INSERT INTO surveillance_import_batches(id,source_name,file_name,dataset_type,status,notes,total_rows,failed_rows)
 VALUES ($1,$2,$3,$4,'PENDING',$5,$6,0)`, batch, "table:"+source.name+":"+batch.String(), source.name, source.dataset,
		"New or changed rows from the "+source.name+" source table", count); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO surveillance_import_raw_rows(id,batch_id,row_number,payload,status)
 SELECT raw_id,$1,row_number() OVER (ORDER BY row_hash),payload,'PENDING' FROM incoming`, batch); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO surveillance_source_row_hashes(source_table,row_hash,raw_row_id)
 SELECT $1,row_hash,raw_id FROM incoming`, source.name); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO selected_batches(id) VALUES ($1)`, batch); err != nil {
		return 0, err
	}
	return count, nil
}

// TableImportWorker runs the importer on an interval while Observatory is ready.
type TableImportWorker struct {
	Importer *TableImporter
	Interval time.Duration
	Ready    func() bool
	// Heartbeat, when set, is called after every attempted run.
	Heartbeat func(context.Context)
}

func (w *TableImportWorker) Start(ctx context.Context) error {
	if w.Interval <= 0 {
		return nil
	}
	// The first run waits for readiness; Observatory may still be migrating.
	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
		next := w.Interval
		if w.Ready == nil || w.Ready() {
			w.runOnce(ctx)
		} else {
			next = 15 * time.Second
		}
		timer.Reset(next)
	}
}

func (w *TableImportWorker) runOnce(ctx context.Context) {
	runCtx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	started := time.Now()
	result, err := w.Importer.Run(runCtx)
	if w.Heartbeat != nil {
		w.Heartbeat(ctx)
	}
	switch {
	case err != nil && ctx.Err() == nil:
		// A shutdown cancels the transaction (rolled back); only real failures are reported.
		log.Error().Err(err).Msg("surveillance source-table import failed; it will retry")
	case err == nil && (len(result.Staged) > 0 || result.Processed > 0 || result.StatusWeeks > 0):
		if result.StatusSQLError != nil {
			log.Warn().Err(result.StatusSQLError).Int("status_weeks", result.StatusWeeks).
				Msg("weekly status SQL failed; statuses were computed by the Go fallback")
		}
		event := log.Info().Int("retried", result.Retried).Int("processed", result.Processed).
			Int("held_for_review", result.Held).Int("status_weeks", result.StatusWeeks).Dur("duration", time.Since(started).Round(time.Millisecond))
		for table, n := range result.Staged {
			event = event.Int("staged_"+table, n)
		}
		event.Msg("surveillance source-table import completed")
	}
}
