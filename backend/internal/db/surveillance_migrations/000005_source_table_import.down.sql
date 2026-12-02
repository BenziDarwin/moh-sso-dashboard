-- The ledger is derived bookkeeping. Staged rows and facts are retained; a later
-- import without it re-stages source rows, and facts upsert to the same values.
DROP TABLE IF EXISTS surveillance_source_row_hashes;
