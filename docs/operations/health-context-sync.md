# Health context sync

This page covers how health contexts and group mappings are seeded at startup and reconciled with Keycloak groups, including the operating procedure, rollback and troubleshooting. It is for operators and administrators.

## Startup seed

`backend/config/system-rbac.seed.yaml` may define:

```yaml
healthContexts:
  - code: UG
    name: Uganda
    type: NATIONAL
    source: SYSTEM
    enabled: true

groupContextMappings:
  - groupPath: /MOH/Platform Administrators
    contextCode: UG
    scopeMode: NODE_AND_DESCENDANTS
```

A `healthContexts` entry takes `code`, `name`, `type`, and optionally
`parentCode`, `source`, `enabled` and `metadata`. Scope mode belongs to the
group mapping, not the node (`SeedHealthContext` and `SeedGroupContextMapping`
in `backend/internal/features/system_rbac/seed.go`). Mappings are explicit. Group path parsing is not used to infer facilities or
districts. Generic seed files must not contain production user assignments.

The seed is applied at startup when `RBAC_STARTUP_SEED_ENABLED=true`, before
realm-export or live Keycloak group sync. Startup applies hierarchy parents before
children. A mapping must reference a group that already exists in the portal RBAC
registry, either defined in the same seed's `groups` or synced earlier. An
unknown `groupPath` fails the seed transaction. Keycloak membership synchronization remains responsible for the
members of those groups; health context does not become an identity provider.

## Operational procedure

### Seed the shipped Uganda geography

Primary migration 60 already installs the repository's geography reference
snapshot and creates the corresponding health-context nodes through database
triggers. To restore missing reference rows or missing context links after that
migration, generate and apply the repeatable seed:

```sh
python3 infra/scripts/seed-health-context.py > /tmp/health-context.seed.sql
psql "$PRIMARY_DATABASE_URL" -X -v ON_ERROR_STOP=1 -f /tmp/health-context.seed.sql
```

`PRIMARY_DATABASE_URL` must identify the portal's primary PostgreSQL database.
Apply primary migrations through version 60 first. The generator only emits
SQL; review the generated file before applying it. The seed runs in one
transaction, serializes concurrent seed runs, inserts missing reference rows,
and uses the existing geography triggers to populate contexts and closure links.
Existing matching geography rows, context IDs, disabled states, and user/group
assignments are retained. No user or group assignments are added.

The source is the historical snapshot embedded in
`backend/internal/db/migrations/000060_primary_geography_registry.up.sql`,
recovered from repository commit `34e056ce1df7514a639841971bfbcc108364bf00`:
17 regions, 146 districts, 177 legacy sub-county/reporting labels, and 6,150
facilities. These are the repository's existing reference labels, not a claim
of current administrative boundaries or facility completeness. Geographic
nodes use `geography-*` aliases and source `PRIMARY_GEOGRAPHY`; the seed does
not manufacture DHIS2 or warehouse aliases where the dataset lacks them.
Future authoritative dataset updates should be reviewed separately.

Run the PostgreSQL regression test with Docker available:

```sh
python3 infra/scripts/test-health-context-seed.py
```

### Review assignments and mappings

1. Synchronize Keycloak groups into the portal RBAC registry.
2. Create or import health-context nodes.
3. Add stable aliases for surveillance, DHIS2, DWH, or other identifiers.
4. Map Keycloak-backed portal groups to contexts and choose a scope mode.
5. Open RBAC Management and review the Health Context drift report.
6. Preview the proposed group mappings. A preview never mutates assignments.
7. Apply only reviewed mappings with an actor that has
   `health_contexts:sync`.
8. Review effective access for representative users.
9. Test a denied sibling context before enabling feature enforcement.
10. Audit the mapping and assignment changes.

### Reconciliation behaviour

Missing, renamed, deleted, and unmapped Keycloak groups should be reviewed
before destructive reconciliation. Applying mappings is non-destructive by
default. `replaceExisting` replaces mappings only for groups explicitly present
in that request; it does not globally delete mappings for omitted groups.

### Drift report

The drift endpoint reports missing Keycloak links, disabled groups, unmapped
groups, inactive contexts, and mappings that are in sync. Apply operations are
audited with the actor, requested mapping count, replacement mode, and result.
Recipient or group-member identities are not written to sync audit metadata.

## Failure and rollback

- Do not apply while Keycloak group synchronization is unhealthy.
- Export or record the current mappings before a large reconciliation.
- Correct invalid or disabled context nodes before retrying.
- Restore a mapping by applying its previous group/context/scope tuple.
- Never enable automated destructive cleanup merely to clear a drift warning.
- A failed transaction leaves the previous mappings unchanged.

## Troubleshooting

- No contexts in `/auth/me`: every user receives the National `DEFAULT` baseline
  while the `UG` node is enabled, so check that node first. Then check the
  backend log for `[AUTH ME] health context resolution failed`, and verify
  direct/group assignments and group member synchronization.
- Selection denied: verify node is enabled and assignment covers the selected
  node.
- Domain record cannot resolve: add the expected namespace/external-ID alias.
- Stale browser selection: the provider falls back to an authorized default;
  clear `moh.activeHealthContextId` only for troubleshooting.
