package clients

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	db "github.com/moh-sso-dashboard/internal/db/sqlc"
	"github.com/moh-sso-dashboard/internal/keycloak"
	logger "github.com/moh-sso-dashboard/internal/log"
)

type toggleStore struct {
	db.Store
	lookupCalled bool
	updates      []db.UpdateClientEnabledParams
	updateError  error
}

func (s *toggleStore) GetClientByID(context.Context, uuid.UUID) (db.Client, error) {
	s.lookupCalled = true
	return db.Client{}, sql.ErrNoRows
}

func (s *toggleStore) UpdateClientEnabled(_ context.Context, params db.UpdateClientEnabledParams) error {
	s.updates = append(s.updates, params)
	return s.updateError
}

func TestToggleKeycloakClientWithoutLocalRow(t *testing.T) {
	for _, tc := range []struct {
		name       string
		enabled    bool
		status     int
		localError error
	}{
		{name: "enable", enabled: true, status: http.StatusNoContent},
		{name: "disable", enabled: false, status: http.StatusNoContent},
		{name: "local sync fails", enabled: true, status: http.StatusNoContent, localError: errors.New("database unavailable")},
		{name: "keycloak rejects update", enabled: true, status: http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := uuid.New()
			updates := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPost && r.URL.Path == "/realms/test/protocol/openid-connect/token" {
					_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "fixture", "expires_in": 300})
					return
				}
				if r.Method != http.MethodPut || r.URL.Path != "/admin/realms/test/clients/"+id.String() {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
					return
				}
				updates++
				var payload map[string]any
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Error(err)
				}
				if len(payload) != 1 || payload["enabled"] != tc.enabled {
					t.Errorf("expected only enabled=%v, got %v", tc.enabled, payload)
				}
				w.WriteHeader(tc.status)
			}))
			defer server.Close()

			store := &toggleStore{updateError: tc.localError}
			repo := NewClientRepository(keycloak.NewAdminClient(server.URL, "test", "admin", "fixture"), nil, store, logger.Logger{})
			err := repo.ToggleClientEnabled(context.Background(), id, tc.enabled)
			if tc.status != http.StatusNoContent {
				if err == nil || len(store.updates) != 0 {
					t.Fatalf("Keycloak rejection must fail without database sync: err=%v, updates=%v", err, store.updates)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				if len(store.updates) != 1 || store.updates[0].ID != id || store.updates[0].Enabled != tc.enabled {
					t.Fatalf("unexpected database sync: %v", store.updates)
				}
			}
			if store.lookupCalled || updates != 1 {
				t.Fatalf("toggle must address Keycloak directly: local lookup=%v, Keycloak updates=%d", store.lookupCalled, updates)
			}
		})
	}
}
