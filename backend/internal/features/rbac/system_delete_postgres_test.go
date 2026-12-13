package rbac

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// A system can be deleted only when retired and without identity sync; the
// delete removes its roles, access roles, machine identities and notification
// log, and records an audit event.
func TestDeleteSystemPostgres(t *testing.T) {
	repo, db := manifestTestRepository(t)
	ctx := context.Background()
	// Stand-ins for the notification tables migration 50 refers to.
	if _, err := db.ExecContext(ctx, `CREATE TABLE notifications (id UUID PRIMARY KEY);
CREATE TABLE notification_deliveries (id UUID PRIMARY KEY);
CREATE TABLE email_outbox (metadata JSONB)`); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"000049_application_identities.up.sql", "000050_application_notifications.up.sql", "000062_identity_sync_integrations.up.sql"} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "db", "migrations", name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, string(raw)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}

	seed := func(clientID, status string) {
		t.Helper()
		if _, err := db.ExecContext(ctx, `
WITH s AS (INSERT INTO ihp_systems (client_id, display_name, lifecycle_status) VALUES ($1, $1, $2) RETURNING id),
     r AS (INSERT INTO ihp_system_roles (system_id, role_name) SELECT id, 'user' FROM s RETURNING system_id)
INSERT INTO ihp_system_access_roles (system_id, role_name) SELECT system_id, 'user' FROM r`, clientID, status); err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO ihp_application_identities (oauth_client_id, application_client_id, subject, enabled) VALUES ($1 || '-machine', $1, 'svc', true)`, clientID); err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO ihp_application_notifications (application_client_id, idempotency_key, request_hash, created_by) VALUES ($1, 'k1', 'h', 'svc')`, clientID); err != nil {
			t.Fatal(err)
		}
	}
	count := func(query, clientID string) int {
		t.Helper()
		var n int
		if err := db.QueryRowContext(ctx, query, clientID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	seed("live-app", "active")
	if err := repo.DeleteSystem(ctx, "live-app", "admin", "cleanup", false); !errors.Is(err, ErrSystemNotRetired) {
		t.Fatalf("active system: want ErrSystemNotRetired, got %v", err)
	}

	seed("synced-app", "retired")
	if _, err := db.ExecContext(ctx, `INSERT INTO ihp_identity_sync_integrations (application_client_id, origin, sync_client_id, access_role, credential_ref, account_id_format)
VALUES ('synced-app', 'https://synced.example.org', 'synced-app-machine', 'user', 'env:SYNC_SECRET', 'uuid')`); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteSystem(ctx, "synced-app", "admin", "cleanup", false); !errors.Is(err, ErrSystemHasIdentitySync) {
		t.Fatalf("system with identity sync: want ErrSystemHasIdentitySync, got %v", err)
	}

	seed("old-app", "retired")
	if err := repo.DeleteSystem(ctx, "old-app", "admin", "replaced by new-app", true); err != nil {
		t.Fatalf("DeleteSystem: %v", err)
	}
	for name, query := range map[string]string{
		"system":        `SELECT count(*) FROM ihp_systems WHERE client_id = $1`,
		"roles":         `SELECT count(*) FROM ihp_system_roles r WHERE NOT EXISTS (SELECT 1 FROM ihp_systems s WHERE s.id = r.system_id) AND $1 <> ''`,
		"access roles":  `SELECT count(*) FROM ihp_system_access_roles a WHERE NOT EXISTS (SELECT 1 FROM ihp_systems s WHERE s.id = a.system_id) AND $1 <> ''`,
		"identities":    `SELECT count(*) FROM ihp_application_identities WHERE application_client_id = $1`,
		"notifications": `SELECT count(*) FROM ihp_application_notifications WHERE application_client_id = $1`,
	} {
		if n := count(query, "old-app"); n != 0 {
			t.Fatalf("%s left behind: %d", name, n)
		}
	}
	if n := count(`SELECT count(*) FROM ihp_rbac_audit_events WHERE action = 'system.deleted' AND system_client_id = $1 AND details->>'reason' = 'replaced by new-app'`, "old-app"); n != 1 {
		t.Fatalf("expected one system.deleted audit event, got %d", n)
	}
	// The other systems are untouched.
	for _, clientID := range []string{"live-app", "synced-app"} {
		if n := count(`SELECT count(*) FROM ihp_systems WHERE client_id = $1`, clientID); n != 1 {
			t.Fatalf("%s was removed", clientID)
		}
	}
	if err := repo.DeleteSystem(ctx, "old-app", "admin", "again", false); err == nil {
		t.Fatal("deleting a missing system succeeded")
	}
}
