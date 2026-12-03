-- Observatory tables as a data tool copies them: column types and NOT NULL
-- only, with no defaults, keys, constraints or indexes, and no alerts table or
-- migration history. Shape only; no rows.
CREATE TYPE risk_level AS ENUM ('MAROON', 'RED', 'YELLOW', 'GREEN');
CREATE TABLE regions (id uuid NOT NULL, name text NOT NULL, code text,
  created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL);
CREATE TABLE districts (id uuid NOT NULL, name text NOT NULL, region_id uuid, code text,
  created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL);
CREATE TABLE sub_counties (id uuid NOT NULL, name text NOT NULL, district_id uuid NOT NULL, code text,
  created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL);
CREATE TABLE facilities (id uuid NOT NULL, external_id text, name text NOT NULL, district_id uuid,
  sub_county_id uuid, region_id uuid, facility_level text, facility_type text, dhis2_org_unit_id text,
  latitude numeric(10,7), longitude numeric(10,7), created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL);
CREATE TABLE diseases (id uuid NOT NULL, name text NOT NULL, short_name text, code text, category text,
  is_active boolean NOT NULL, created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL);
CREATE TABLE indicators (id uuid NOT NULL, name text NOT NULL, short_name text, code text, indicator_type text,
  is_active boolean NOT NULL, created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL);
CREATE TABLE epi_weeks (id uuid NOT NULL, epi_year integer NOT NULL, epi_week integer NOT NULL,
  week_start_date date, week_end_date date, created_at timestamptz NOT NULL);
CREATE TABLE disease_indicators (id uuid NOT NULL, disease_id uuid NOT NULL, indicator_id uuid NOT NULL,
  is_active boolean NOT NULL, created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL);
CREATE TABLE weekly_status (id uuid NOT NULL, region_id uuid, district_id uuid, sub_county_id uuid,
  disease_id uuid, indicator_id uuid, epi_week_id uuid NOT NULL, status risk_level NOT NULL, source_name text,
  imported_at timestamptz NOT NULL, created_at timestamptz NOT NULL);
CREATE TABLE surveillance_import_batches (id uuid NOT NULL, source_name text NOT NULL, file_name text,
  dataset_type text NOT NULL, imported_by text, imported_at timestamptz NOT NULL, status text NOT NULL, notes text,
  total_rows integer NOT NULL, success_rows integer NOT NULL, failed_rows integer NOT NULL,
  completed_at timestamptz, document_id uuid);
CREATE TABLE surveillance_import_raw_rows (id uuid NOT NULL, batch_id uuid NOT NULL, row_number integer NOT NULL,
  payload jsonb NOT NULL, created_at timestamptz NOT NULL, status text NOT NULL, error_message text);
CREATE TABLE facility_weekly_metrics (id uuid NOT NULL, source_record_id text, facility_id uuid NOT NULL,
  disease_id uuid, indicator_id uuid, epi_week_id uuid NOT NULL, metric_value numeric(14,2), source_name text,
  imported_at timestamptz NOT NULL, created_at timestamptz NOT NULL);
