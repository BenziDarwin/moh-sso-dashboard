package platform

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// Unbinding removes only the named binding of the named application, keeps
// a machine client identity sync uses, and records an audit event.
func TestRemoveIdentityPostgres(t *testing.T) {
	dsn := os.Getenv("MOH_REGISTRY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("run make migrations-check for disposable PostgreSQL")
	}
	parsed, err := url.Parse(dsn)
	if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") {
		t.Fatal("test database must be a PostgreSQL URL")
	}
	admin, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	ctx := context.Background()
	schema := "platform_remove_" + uuid.NewString()[:8]
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+pq.QuoteIdentifier(schema)); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = admin.ExecContext(ctx, "DROP SCHEMA "+pq.QuoteIdentifier(schema)+" CASCADE") }()
	query := parsed.Query()
	query.Set("search_path", schema)
	parsed.RawQuery = query.Encode()
	db, err := sql.Open("postgres", parsed.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, name := range []string{"000026_create_system_rbac_schema.up.sql", "000027_extend_rbac_governance.up.sql", "000030_add_realm_role_system_roles.up.sql",
		"000033_extend_system_launch_behavior.up.sql", "000038_add_rbac_groups.up.sql", "000048_application_registry_lifecycle.up.sql",
		"000049_application_identities.up.sql", "000061_service_only_system_roles.up.sql", "000062_identity_sync_integrations.up.sql"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "db", "migrations", name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, string(data)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO ihp_systems (client_id, display_name, lifecycle_status, enabled) VALUES ('pilot','Pilot','active',true), ('other','Other','active',true)`)
	exec(`INSERT INTO ihp_system_access_roles (system_id, role_name) SELECT id, 'user' FROM ihp_systems WHERE client_id = 'pilot'`)
	exec(`INSERT INTO ihp_application_identities (oauth_client_id, application_client_id, subject, scopes, enabled) VALUES
 ('pilot-alerts','pilot','00000000-0000-4000-8000-000000000001','{identity:read}',true),
 ('pilot-sync','pilot','00000000-0000-4000-8000-000000000002','{}',true),
 ('other-alerts','other','00000000-0000-4000-8000-000000000003','{}',true)`)
	exec(`INSERT INTO ihp_identity_sync_integrations (application_client_id, origin, sync_client_id, access_role, credential_ref, account_id_format)
 VALUES ('pilot','https://pilot.example.org','pilot-sync','user','env:PILOT_SYNC','uuid')`)
	repo := &PostgresRepository{DB: db}

	if err := repo.RemoveIdentity(ctx, "pilot", "pilot-sync", "operator", "cleanup"); !errors.Is(err, ErrIdentityUsedBySync) {
		t.Fatalf("sync client: want ErrIdentityUsedBySync, got %v", err)
	}
	if err := repo.RemoveIdentity(ctx, "pilot", "other-alerts", "operator", "cleanup"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("another application's client: want sql.ErrNoRows, got %v", err)
	}
	if err := repo.RemoveIdentity(ctx, "pilot", "pilot-alerts", "operator", "alerts moved to the new backend"); err != nil {
		t.Fatalf("RemoveIdentity: %v", err)
	}
	var remaining []string
	rows, err := db.QueryContext(ctx, `SELECT oauth_client_id FROM ihp_application_identities ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id string
		_ = rows.Scan(&id)
		remaining = append(remaining, id)
	}
	_ = rows.Close()
	if len(remaining) != 2 || remaining[0] != "other-alerts" || remaining[1] != "pilot-sync" {
		t.Fatalf("remaining bindings %v", remaining)
	}
	var audited int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM ihp_rbac_audit_events WHERE action = 'application.identity.removed'
 AND resource_id = 'pilot-alerts' AND details->>'reason' = 'alerts moved to the new backend' AND details->'scopes' ? 'identity:read'`).Scan(&audited); err != nil || audited != 1 {
		t.Fatalf("audit events %d, %v", audited, err)
	}
}
