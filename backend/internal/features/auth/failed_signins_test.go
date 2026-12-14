package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/moh-sso-dashboard/internal/authz"
	db "github.com/moh-sso-dashboard/internal/db/sqlc"
)

type signInReadFixture struct {
	calls int
	args  db.RecentFailedSignInsParams
	rows  []db.RecentFailedSignInsRow
	err   error
}

func (s *signInReadFixture) RecentFailedSignIns(_ context.Context, args db.RecentFailedSignInsParams) ([]db.RecentFailedSignInsRow, error) {
	s.calls++
	s.args = args
	return s.rows, s.err
}

func TestFailedSignInsRead(t *testing.T) {
	gin.SetMode(gin.TestMode)
	valid := "/admin/auth/failed-signins?from=2026-12-13T12:00:00Z&to=2026-12-14T12:00:00Z"
	for _, name := range []string{"populated", "empty", "database failure", "invalid dates", "reversed dates", "oversized range", "no permission", "not admin"} {
		t.Run(name, func(t *testing.T) {
			store := &signInReadFixture{}
			timestamp := time.Date(2026, 12, 14, 11, 0, 0, 0, time.UTC)
			if name == "populated" {
				store.rows = []db.RecentFailedSignInsRow{{ID: uuid.New(), CreatedAt: sql.NullTime{Time: timestamp, Valid: true}, Username: "Unknown user", ClientID: "portal", Ip: "192.0.2.1", Total: 25}}
			}
			if name == "database failure" {
				store.err = errors.New("private database details")
			}
			h := newTestHandler(&fakeAuthService{})
			h.SetFailedSignInStore(store)
			router := gin.New()
			router.Use(func(c *gin.Context) {
				actor := authz.Context{UserID: uuid.NewString(), IsAdmin: name != "not admin", Permissions: []authz.Permission{authz.PermissionAuditRead}}
				if name == "no permission" {
					actor.Permissions = nil
				}
				c.Set(authz.ContextKey, actor)
			})
			RegisterAdminRoutes(router.Group("/admin"), h)
			path := valid
			switch name {
			case "invalid dates":
				path = "/admin/auth/failed-signins?from=bad&to=bad"
			case "reversed dates":
				path = "/admin/auth/failed-signins?from=2026-12-14T12:00:00Z&to=2026-12-13T12:00:00Z"
			case "oversized range":
				path = "/admin/auth/failed-signins?from=2026-12-12T12:00:00Z&to=2026-12-14T12:00:00Z"
			}
			res := httptest.NewRecorder()
			router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
			expected := http.StatusOK
			switch name {
			case "invalid dates", "reversed dates", "oversized range":
				expected = http.StatusBadRequest
			case "no permission", "not admin":
				expected = http.StatusForbidden
			case "database failure":
				expected = http.StatusInternalServerError
			}
			if res.Code != expected {
				t.Fatalf("status %d: %s", res.Code, res.Body.String())
			}
			if expected == http.StatusOK {
				var body struct {
					Data FailedSignInsResponse `json:"data"`
				}
				if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				if body.Data.Items == nil {
					t.Fatal("items must be an array")
				}
				if name == "populated" && (body.Data.Count != 25 || len(body.Data.Items) != 1 || body.Data.Items[0].IP != "192.0.2.1") {
					t.Fatalf("incomplete history: %+v", body.Data)
				}
				if name == "empty" && body.Data.Count != 0 {
					t.Fatal("empty history must be zero")
				}
				if store.args.EndTime.Sub(store.args.StartTime) != 24*time.Hour {
					t.Fatal("window changed")
				}
			}
			if expected == http.StatusBadRequest || expected == http.StatusForbidden {
				if store.calls != 0 {
					t.Fatal("rejected request accessed sign-in history")
				}
			}
		})
	}
}
