-- Rows imported from source tables that an external analysis job rewrites
-- (data, eidsr). Each distinct source row is staged once: its fingerprint is
-- recorded here, so repeated or full-reload dumps add only new or changed rows.
CREATE TABLE IF NOT EXISTS surveillance_source_row_hashes (
  source_table TEXT NOT NULL,
  row_hash TEXT NOT NULL,
  raw_row_id UUID NOT NULL REFERENCES surveillance_import_raw_rows(id) ON DELETE CASCADE,
  first_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (source_table, row_hash)
);

CREATE INDEX IF NOT EXISTS idx_surveillance_source_row_hashes_raw_row
  ON surveillance_source_row_hashes(raw_row_id);
