-- Computed weekly_status rows are retained; only the bookkeeping is removed.
DROP INDEX IF EXISTS idx_facility_weekly_metrics_epi_week;
DROP TABLE IF EXISTS surveillance_status_computations;
