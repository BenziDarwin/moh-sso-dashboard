package rbac

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

// A copied group has the same grants and no members.
func TestDuplicateGroupPostgres(t *testing.T) {
	repo, db := manifestTestRepository(t)
	ctx := context.Background()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO ihp_systems (client_id, display_name, lifecycle_status) VALUES ('alerts', 'Alerts', 'active')`)
	exec(`INSERT INTO ihp_system_roles (system_id, role_name) SELECT id, 'viewer' FROM ihp_systems WHERE client_id = 'alerts'`)
	exec(`INSERT INTO ihp_permissions (permission_key) VALUES ('reports:read'), ('reports:write')`)
	var sourceID string
	if err := db.QueryRowContext(ctx, `INSERT INTO ihp_rbac_groups (path, name, display_name, description, keycloak_group_id)
 VALUES ('/dhos', 'dhos', 'District health officers', 'All DHOs', 'kc-1') RETURNING id::text`).Scan(&sourceID); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO ihp_rbac_group_realm_roles (group_id, realm_role) VALUES ($1, 'portal-user')`, sourceID)
	exec(`INSERT INTO ihp_rbac_group_system_roles (group_id, system_role_id) SELECT $1, id FROM ihp_system_roles`, sourceID)
	exec(`INSERT INTO ihp_rbac_group_permissions (group_id, permission_id) SELECT $1, id FROM ihp_permissions`, sourceID)
	exec(`INSERT INTO ihp_rbac_group_members (group_id, user_id, username) VALUES ($1, 'u1', 'alice')`, sourceID)

	service := NewService(repo, &testUserLookup{})
	copy, err := service.DuplicateGroup(ctx, sourceID, DuplicateGroupInput{Path: "regional-officers"}, "admin")
	if err != nil {
		t.Fatalf("DuplicateGroup: %v", err)
	}
	if copy.ID == sourceID || copy.Path != "/regional-officers" || copy.Name != "regional-officers" || copy.DisplayName != "District health officers" ||
		copy.Description != "All DHOs" || copy.KeycloakGroupID != "" || copy.MemberCount != 0 {
		t.Fatalf("copy: %+v", copy)
	}
	if len(copy.RealmRoles) != 1 || len(copy.SystemRoles) != 1 || len(copy.Permissions) != 2 {
		t.Fatalf("copy grants: realm %v, system %v, permissions %d", copy.RealmRoles, copy.SystemRoles, len(copy.Permissions))
	}
	var audited int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM ihp_rbac_audit_events WHERE action = 'group.duplicated' AND resource_id = $1
 AND details->>'source' = '/dhos' AND (details->>'permissions')::int = 2`, copy.ID).Scan(&audited); err != nil || audited != 1 {
		t.Fatalf("audit events %d, %v", audited, err)
	}
	named, err := service.DuplicateGroup(ctx, sourceID, DuplicateGroupInput{Path: "/dhos/acting", DisplayName: "Acting DHOs"}, "admin")
	if err != nil || named.DisplayName != "Acting DHOs" || named.Name != "acting" {
		t.Fatalf("named copy: %+v, %v", named, err)
	}

	if _, err := service.DuplicateGroup(ctx, sourceID, DuplicateGroupInput{Path: "/regional-officers"}, "admin"); !errors.Is(err, ErrGroupExists) {
		t.Fatalf("existing path: want ErrGroupExists, got %v", err)
	}
	if _, err := service.DuplicateGroup(ctx, "00000000-0000-0000-0000-000000000000", DuplicateGroupInput{Path: "/x"}, "admin"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing source: want sql.ErrNoRows, got %v", err)
	}
	for _, path := range []string{"", "/", "/a//b"} {
		if _, err := service.DuplicateGroup(ctx, sourceID, DuplicateGroupInput{Path: path}, "admin"); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("path %q: want ErrInvalidInput, got %v", path, err)
		}
	}
}
