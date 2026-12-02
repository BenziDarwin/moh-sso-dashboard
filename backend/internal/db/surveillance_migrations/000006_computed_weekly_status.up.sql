-- Weekly disease status (the tiles and map colours) is computed from facility
-- facts. A row here means the week's national, region and district statuses
-- were computed by the given rules version; deleting it, or a newer version,
-- makes the importer recompute that week.
CREATE TABLE IF NOT EXISTS surveillance_status_computations (
  epi_week_id UUID PRIMARY KEY REFERENCES epi_weeks(id) ON DELETE CASCADE,
  rules_version INT NOT NULL,
  computed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Status computation reads one week of facts at a time.
CREATE INDEX IF NOT EXISTS idx_facility_weekly_metrics_epi_week
  ON facility_weekly_metrics(epi_week_id);
