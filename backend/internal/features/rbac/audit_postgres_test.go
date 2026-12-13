package rbac

import (
	"context"
	"encoding/json"
	"testing"
)

// Audit events and change requests keep JSON in jsonb columns read back as
// text. Reading them through the real driver failed with "unsupported Scan,
// storing driver.Value type string into type *json.RawMessage", so the audit
// trail and change requests never loaded once they had a row.
func TestAuditEventsAndChangeRequestsReadBackPostgres(t *testing.T) {
	repo, _ := manifestTestRepository(t)
	ctx := context.Background()

	if err := repo.RecordAuditEvent(ctx, AuditEvent{
		Action:       "rbac.sync_applied",
		ResourceType: "sync",
		ResourceID:   "live-keycloak",
		Details:      json.RawMessage(`{"systemsSynced":14}`),
	}); err != nil {
		t.Fatal(err)
	}
	events, err := repo.ListAuditEvents(ctx, AuditFilter{Limit: 100})
	if err != nil {
		t.Fatalf("ListAuditEvents: %v", err)
	}
	if len(events) != 1 || events[0].Action != "rbac.sync_applied" {
		t.Fatalf("unexpected events %+v", events)
	}
	var details map[string]int
	if err := json.Unmarshal(events[0].Details, &details); err != nil || details["systemsSynced"] != 14 {
		t.Fatalf("details read back as %s (%v)", events[0].Details, err)
	}

	created, err := repo.CreateChangeRequest(ctx, ChangeRequestInput{
		Action:       "role.permissions.update",
		ResourceType: "role",
		ResourceID:   "alerts/viewer",
		Payload:      json.RawMessage(`{"permissions":["alerts:read"]}`),
		RiskLevel:    "low",
	})
	if err != nil {
		t.Fatalf("CreateChangeRequest: %v", err)
	}
	if string(created.Payload) == "" {
		t.Fatal("created change request has no payload")
	}
	requests, err := repo.ListChangeRequests(ctx)
	if err != nil {
		t.Fatalf("ListChangeRequests: %v", err)
	}
	if len(requests) != 1 || requests[0].ID != created.ID {
		t.Fatalf("unexpected change requests %+v", requests)
	}
	var payload map[string][]string
	if err := json.Unmarshal(requests[0].Payload, &payload); err != nil || len(payload["permissions"]) != 1 {
		t.Fatalf("payload read back as %s (%v)", requests[0].Payload, err)
	}

	approved, err := repo.UpdateChangeRequestStatus(ctx, created.ID, "approved", "ok", "reviewer")
	if err != nil {
		t.Fatalf("UpdateChangeRequestStatus: %v", err)
	}
	if approved.Status != "approved" || string(approved.Payload) == "" {
		t.Fatalf("unexpected approved change request %+v", approved)
	}
}
