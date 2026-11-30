package keycloak

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

// newRealmUsersServer serves a realm of `total` users like Keycloak's
// GET /admin/realms/{realm}/users: 100 users when "max" is absent, and at most
// min(max, serverCap) per request (serverCap <= 0 means no cap). When
// ignoreFirst is true it returns the first page for every request.
func newRealmUsersServer(t *testing.T, total, serverCap int, ignoreFirst bool) (*httptest.Server, *int) {
	t.Helper()
	users := make([]UserInfo, total)
	for i := range users {
		users[i] = UserInfo{
			ID:       fmt.Sprintf("u%d", i),
			Username: fmt.Sprintf("user%d", i),
			Email:    fmt.Sprintf("user%d@example.org", i),
		}
	}
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/realms/test/protocol/openid-connect/token":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "test-token", "expires_in": 300})
		case "/admin/realms/test/users":
			requests++
			first, _ := strconv.Atoi(r.URL.Query().Get("first"))
			max, err := strconv.Atoi(r.URL.Query().Get("max"))
			if err != nil || max <= 0 {
				max = 100 // Keycloak default when max is absent
			}
			if serverCap > 0 && max > serverCap {
				max = serverCap
			}
			if ignoreFirst {
				first = 0
			}
			if first > len(users) {
				first = len(users)
			}
			end := first + max
			if end > len(users) {
				end = len(users)
			}
			_ = json.NewEncoder(w).Encode(users[first:end])
		default:
			t.Errorf("unexpected request %s", r.URL.String())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	return server, &requests
}

func TestListUsersReturnsUsersBeyondKeycloakDefaultPage(t *testing.T) {
	for _, tc := range []struct {
		name      string
		total     int
		serverCap int
	}{
		{"fewer than one page", 42, 0},
		{"exact multiple of page size", 300, 0},
		{"partial last page", 257, 0},
		{"server caps page below requested size", 257, 50},
		{"empty realm", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, _ := newRealmUsersServer(t, tc.total, tc.serverCap, false)
			defer server.Close()
			client := NewAdminClient(server.URL, "test", "admin", "secret")

			users, err := client.ListUsers()
			if err != nil {
				t.Fatal(err)
			}
			if len(users) != tc.total {
				t.Fatalf("got %d users, want %d", len(users), tc.total)
			}
			for i, user := range users {
				if want := fmt.Sprintf("u%d", i); user.ID != want {
					t.Fatalf("user %d has id %q, want %q", i, user.ID, want)
				}
			}
		})
	}
}

func TestListUsersStopsWhenServerIgnoresFirst(t *testing.T) {
	server, requests := newRealmUsersServer(t, 250, 0, true)
	defer server.Close()
	client := NewAdminClient(server.URL, "test", "admin", "secret")

	users, err := client.ListUsers()
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 100 {
		t.Fatalf("got %d users, want the 100 distinct users the server returns", len(users))
	}
	if *requests != 2 {
		t.Fatalf("made %d requests, want 2 (the second page adds no new users)", *requests)
	}
}

func TestListUsersReturnsKeycloakErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/realms/test/protocol/openid-connect/token" {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "test-token", "expires_in": 300})
			return
		}
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":"forbidden"}`))
	}))
	defer server.Close()
	client := NewAdminClient(server.URL, "test", "admin", "secret")

	if _, err := client.ListUsers(); err == nil {
		t.Fatal("expected an error when Keycloak rejects the request")
	}
}
