-- Move Observatory tables created in public (by builds that relied on the
-- role's default search_path) into the surveillance schema, in one transaction.
--
-- ALTER ... SET SCHEMA keeps every row, UUID, index, constraint, default and
-- the migration history; nothing is copied or recreated. Tables the portal does
-- not own (for example data-team drops such as public.data) stay where they are,
-- and so does the pgcrypto extension.
--
-- Back up the database and stop the backend first. Run as the table owner:
--   psql -X -v ON_ERROR_STOP=1 -d observatory -f move-observatory-to-surveillance-schema.sql
\set ON_ERROR_STOP on
BEGIN;

DO $$
DECLARE
  portal_tables text[] := ARRAY[
    'schema_migrations',
    'regions', 'districts', 'sub_counties', 'facilities',
    'diseases', 'indicators', 'disease_indicators', 'epi_weeks',
    'facility_weekly_metrics', 'weekly_status', 'alerts',
    'surveillance_import_batches', 'surveillance_import_raw_rows',
    'geography_replica_identity', 'geography_replica_links', 'geography_replica_origin'];
  portal_types text[] := ARRAY['risk_level', 'alert_status'];
  name text;
BEGIN
  IF to_regclass('surveillance.schema_migrations') IS NOT NULL THEN
    RAISE EXCEPTION 'surveillance.schema_migrations already exists; refusing to merge two Observatory installations';
  END IF;
  IF to_regclass('public.schema_migrations') IS NULL THEN
    RAISE EXCEPTION 'public.schema_migrations not found; nothing to move';
  END IF;
  CREATE SCHEMA IF NOT EXISTS surveillance;
  FOREACH name IN ARRAY portal_tables LOOP
    IF to_regclass('public.' || name) IS NOT NULL THEN
      EXECUTE format('ALTER TABLE public.%I SET SCHEMA surveillance', name);
      RAISE NOTICE 'moved table %', name;
    END IF;
  END LOOP;
  FOREACH name IN ARRAY portal_types LOOP
    IF to_regtype('public.' || name) IS NOT NULL THEN
      EXECUTE format('ALTER TYPE public.%I SET SCHEMA surveillance', name);
      RAISE NOTICE 'moved type %', name;
    END IF;
  END LOOP;
END $$;

COMMIT;
