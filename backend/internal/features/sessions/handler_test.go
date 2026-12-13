package sessions

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/moh-sso-dashboard/internal/authz"
	userfeature "github.com/moh-sso-dashboard/internal/features/users"
	"github.com/moh-sso-dashboard/internal/keycloak"
)

const (
	alice = "00000000-0000-4000-8000-00000000000a"
	bob   = "00000000-0000-4000-8000-00000000000b"
)

type fakeSessions struct {
	byUser    map[string][]keycloak.Session
	ended     []string
	loggedOut []string
}

func (f *fakeSessions) GetUserSessions(userID string) ([]keycloak.Session, error) {
	return f.byUser[userID], nil
}
func (f *fakeSessions) LogoutSession(id string) error { f.ended = append(f.ended, id); return nil }
func (f *fakeSessions) LogoutUser(id string) error {
	f.loggedOut = append(f.loggedOut, id)
	return nil
}

func sessionsRouter(repo *fakeSessions, signedIn string, permissions ...authz.Permission) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	protected := router.Group("/api/v1")
	protected.Use(func(c *gin.Context) {
		c.Set(authz.ContextKey, authz.Context{UserID: signedIn, Permissions: permissions})
		c.Set("user_id", signedIn)
	})
	RegisterProtectedRoutes(protected, NewHandler(NewService(repo)))
	// The users feature registers /admin/users/:id/...; both must coexist.
	userfeature.RegisterAdminRoutes(protected.Group("/admin"), userfeature.NewHandler(nil, nil, nil), nil)
	return router
}

func send(router *gin.Engine, method, path string) int {
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(method, path, nil))
	return w.Code
}

// Ending a session by ID used to work for any session in the realm.
func TestUsersEndOnlyTheirOwnSessions(t *testing.T) {
	repo := &fakeSessions{byUser: map[string][]keycloak.Session{alice: {{ID: "alice-1"}}, bob: {{ID: "bob-1"}}}}
	router := sessionsRouter(repo, alice, authz.PermissionPortalAccess)
	if code := send(router, http.MethodDelete, "/api/v1/sessions/bob-1"); code != http.StatusNotFound {
		t.Fatalf("ending someone else's session: %d", code)
	}
	if code := send(router, http.MethodDelete, "/api/v1/sessions/alice-1"); code != http.StatusNoContent {
		t.Fatalf("ending your own session: %d", code)
	}
	if len(repo.ended) != 1 || repo.ended[0] != "alice-1" {
		t.Fatalf("ended %v", repo.ended)
	}
}

func TestAdministratorsManageAnotherUsersSessions(t *testing.T) {
	repo := &fakeSessions{byUser: map[string][]keycloak.Session{bob: {{ID: "bob-1"}}}}
	reader := sessionsRouter(repo, alice, authz.PermissionUsersRead)
	if code := send(reader, http.MethodGet, "/api/v1/admin/users/"+bob+"/sessions"); code != http.StatusOK {
		t.Fatalf("listing with users:read: %d", code)
	}
	if code := send(reader, http.MethodPost, "/api/v1/admin/users/"+bob+"/logout"); code != http.StatusForbidden {
		t.Fatalf("signing out with users:read only: %d", code)
	}

	writer := sessionsRouter(repo, alice, authz.PermissionUsersRead, authz.PermissionUsersWrite)
	if code := send(writer, http.MethodDelete, "/api/v1/admin/users/"+bob+"/sessions/other-session"); code != http.StatusNotFound {
		t.Fatalf("ending a session that is not the user's: %d", code)
	}
	if code := send(writer, http.MethodDelete, "/api/v1/admin/users/"+bob+"/sessions/bob-1"); code != http.StatusNoContent {
		t.Fatalf("ending the user's session: %d", code)
	}
	if code := send(writer, http.MethodPost, "/api/v1/admin/users/"+bob+"/logout"); code != http.StatusNoContent {
		t.Fatalf("signing the user out everywhere: %d", code)
	}
	if code := send(writer, http.MethodPost, "/api/v1/admin/users/not-a-uuid/logout"); code != http.StatusBadRequest {
		t.Fatalf("invalid user ID: %d", code)
	}
	if len(repo.ended) != 1 || len(repo.loggedOut) != 1 || repo.loggedOut[0] != bob {
		t.Fatalf("ended %v, signed out %v", repo.ended, repo.loggedOut)
	}
}
