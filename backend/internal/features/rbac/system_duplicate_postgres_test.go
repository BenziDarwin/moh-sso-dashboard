package rbac

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

// A copy carries the settings, roles, role permissions and access roles, starts
// registered and disabled, and loses the manifest.
func TestDuplicateSystemPostgres(t *testing.T) {
	repo, db := manifestTestRepository(t)
	ctx := context.Background()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO ihp_systems (client_id, display_name, description, launch_url, owner_team, owner_email, system_type, launch_mode, lifecycle_status, enabled, metadata)
 VALUES ('alerts', 'Alerts', 'Outbreak alerts', 'https://alerts.example.org', 'Surveillance', 'alerts@example.org', 'external', 'new_tab', 'active', true,
 '{"railPlacement":"main","applicationManifest":{"kind":"Application"}}')`)
	exec(`INSERT INTO ihp_permissions (permission_key) VALUES ('alerts:read'), ('alerts:write')`)
	exec(`INSERT INTO ihp_system_roles (system_id, role_name, display_name, service_only)
 SELECT id, r.name, r.label, r.service FROM ihp_systems, (VALUES ('viewer','Viewer',false), ('editor','Editor',false), ('sync','Sync',true)) AS r(name, label, service)
 WHERE client_id = 'alerts'`)
	exec(`INSERT INTO ihp_system_role_permissions (system_role_id, permission_id)
 SELECT r.id, p.id FROM ihp_system_roles r JOIN ihp_permissions p ON (r.role_name = 'viewer' AND p.permission_key = 'alerts:read')
   OR (r.role_name = 'editor' AND p.permission_key IN ('alerts:read','alerts:write'))`)
	exec(`INSERT INTO ihp_system_access_roles (system_id, role_name) SELECT id, 'viewer' FROM ihp_systems WHERE client_id = 'alerts'`)

	service := NewService(repo, &testUserLookup{})
	copy, err := service.DuplicateSystem(ctx, "alerts", DuplicateSystemInput{ClientID: "alerts-staging", DisplayName: "Alerts (staging)"}, "admin")
	if err != nil {
		t.Fatalf("DuplicateSystem: %v", err)
	}
	if copy.LifecycleStatus != "registered" || copy.Enabled || copy.DisplayName != "Alerts (staging)" || copy.LaunchURL != "https://alerts.example.org" ||
		copy.OwnerTeam != "Surveillance" || copy.SystemType != "external" || copy.RailPlacement != "main" {
		t.Fatalf("copy settings: %+v", copy.System)
	}
	if len(copy.Roles) != 3 || len(copy.AccessRoles) != 1 || copy.AccessRoles[0] != "viewer" {
		t.Fatalf("copy roles %d, access roles %v", len(copy.Roles), copy.AccessRoles)
	}
	permissionsOf := map[string]int{}
	serviceOnly := map[string]bool{}
	for _, role := range copy.Roles {
		permissionsOf[role.Name] = len(role.Permissions)
		serviceOnly[role.Name] = role.ServiceOnly
	}
	if permissionsOf["viewer"] != 1 || permissionsOf["editor"] != 2 || !serviceOnly["sync"] {
		t.Fatalf("role permissions %v, service-only %v", permissionsOf, serviceOnly)
	}
	var hasManifest bool
	if err := db.QueryRowContext(ctx, `SELECT metadata ? 'applicationManifest' FROM ihp_systems WHERE client_id = 'alerts-staging'`).Scan(&hasManifest); err != nil || hasManifest {
		t.Fatalf("copy kept the manifest: %v %v", hasManifest, err)
	}
	var audited int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM ihp_rbac_audit_events WHERE action = 'system.duplicated' AND system_client_id = 'alerts-staging'
 AND details->>'source' = 'alerts' AND (details->>'rolePermissions')::int = 3`).Scan(&audited); err != nil || audited != 1 {
		t.Fatalf("audit events %d, %v", audited, err)
	}

	// The source keeps its stored manifest for export; the copy has none.
	if exported, err := service.ExportApplicationManifest(ctx, "alerts"); err != nil || !exported.FromImport {
		t.Fatalf("export of the source: fromImport %v, %v", exported.FromImport, err)
	}
	if exported, err := service.ExportApplicationManifest(ctx, "alerts-staging"); err != nil || exported.FromImport || len(exported.Manifest.Spec.Access.Roles) != 1 {
		t.Fatalf("export of the copy: %+v, %v", exported, err)
	}
	if _, err := service.ExportApplicationManifest(ctx, "missing"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("export of a missing application: %v", err)
	}
	if _, err := service.DuplicateSystem(ctx, "alerts", DuplicateSystemInput{ClientID: "alerts-staging", DisplayName: "Again"}, "admin"); !errors.Is(err, ErrSystemExists) {
		t.Fatalf("existing client ID: want ErrSystemExists, got %v", err)
	}
	if _, err := service.DuplicateSystem(ctx, "missing", DuplicateSystemInput{ClientID: "copy", DisplayName: "Copy"}, "admin"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing source: want sql.ErrNoRows, got %v", err)
	}
	for _, input := range []DuplicateSystemInput{{ClientID: "alerts", DisplayName: "Same"}, {ClientID: "bad id", DisplayName: "Spaces"}, {ClientID: "ok", DisplayName: ""}} {
		if _, err := service.DuplicateSystem(ctx, "alerts", input, "admin"); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("%+v: want ErrInvalidInput, got %v", input, err)
		}
	}
}
