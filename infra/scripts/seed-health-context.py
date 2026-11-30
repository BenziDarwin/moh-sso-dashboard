#!/usr/bin/env python3
"""Emit a repeatable primary-database health-context seed from the shipped snapshot."""
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[2]
REFERENCE = ROOT / 'backend/internal/db/migrations/000060_primary_geography_registry.up.sql'
MARKER = '-- Historical reference snapshot, missing-only; retain existing IDs and local names.'
LEVELS = (('regions', 'region'), ('districts', 'district'),
          ('sub_counties', 'sub-county'), ('facilities', 'facility'))


def seed_sql():
    migration = REFERENCE.read_text()
    if migration.count(MARKER) != 1 or not migration.rstrip().endswith('COMMIT;'):
        raise ValueError('Unrecognized geography reference migration format')
    snapshot = migration.split(MARKER, 1)[1].rstrip().removesuffix('COMMIT;')
    statements = ["""-- Uganda geography reference v1, recovered from repository commit
-- 34e056ce1df7514a639841971bfbcc108364bf00; reused from primary migration 60.
-- Historical snapshot: 17 regions, 146 districts, 177 legacy reporting labels,
-- 6150 facilities. No claim of current administrative or facility completeness.
-- Run against the PRIMARY database after migrations through version 60.
BEGIN;
SELECT pg_advisory_xact_lock(hashtextextended('moh-health-context-reference-seed', 0));
DO $$ BEGIN
    IF to_regclass('geography.facilities') IS NULL
       OR to_regprocedure('geography.link_context()') IS NULL THEN
        RAISE EXCEPTION 'Apply primary database migrations through version 60 before seeding';
    END IF;
END $$;
INSERT INTO health_context_nodes(code, name, context_type, source)
VALUES ('UG', 'Uganda', 'NATIONAL', 'SYSTEM')
ON CONFLICT (code) DO NOTHING;
"""]
    # Restore missing context links before new child rows are inserted. The
    # existing trigger adopts legacy aliases and preserves disabled contexts.
    for table, kind in LEVELS:
        statements.append(f"""UPDATE geography.{table} AS location SET name = location.name
WHERE NOT EXISTS (
    SELECT 1 FROM health_context_aliases alias
    WHERE alias.namespace = 'geography-{kind}' AND alias.external_id = location.id::text
);
""")
    statements.append(snapshot)
    statements.append("""SELECT context_type, count(*) AS nodes
FROM health_context_nodes WHERE source = 'PRIMARY_GEOGRAPHY'
GROUP BY context_type ORDER BY context_type;
COMMIT;
""")
    return '\n'.join(statements)


if __name__ == '__main__':
    sys.stdout.write(seed_sql())
