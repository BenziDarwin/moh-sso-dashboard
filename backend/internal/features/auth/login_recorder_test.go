package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	db "github.com/moh-sso-dashboard/internal/db/sqlc"
	"github.com/moh-sso-dashboard/internal/keycloak"
)

type loginAuthService struct {
	fakeAuthService
	tokens *keycloak.TokenResponse
}

func (s *loginAuthService) ProcessAuthCode(string, string) (*keycloak.TokenResponse, error) {
	return s.tokens, nil
}

type fakeLoginStore struct {
	calls int
	user  db.RecordUserLoginParams
	err   error
}

func (s *fakeLoginStore) RecordUserLogin(_ context.Context, user db.RecordUserLoginParams) error {
	s.calls++
	s.user = user
	return s.err
}

type fakeLoginCache struct{ deleted []string }

func (c *fakeLoginCache) Del(_ context.Context, key string) error {
	c.deleted = append(c.deleted, key)
	return nil
}

func TestLoginRecordingOnlyAfterSuccessfulSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, scenario := range []string{"success", "invalid state", "missing token", "session failure", "userinfo failure", "database failure"} {
		t.Run(scenario, func(t *testing.T) {
			id := uuid.New()
			svc := &loginAuthService{
				fakeAuthService: fakeAuthService{getMeUser: &keycloak.AuthUser{
					ID: id.String(), Username: "nurse.akello", Email: "akello@example.invalid", Enabled: true,
				}},
				// A lightweight access token has no subject; userinfo supplies the identity.
				tokens: &keycloak.TokenResponse{AccessToken: "lightweight-token", ExpiresIn: 60},
			}
			sessions := &fakeSessionStore{}
			store := &fakeLoginStore{}
			cache := &fakeLoginCache{}
			if scenario == "missing token" {
				svc.tokens = nil
			}
			if scenario == "session failure" {
				sessions.writeErr = errors.New("redis unavailable")
			}
			if scenario == "userinfo failure" {
				svc.getMeErr = errors.New("userinfo unavailable")
			}
			if scenario == "database failure" {
				store.err = errors.New("database unavailable")
			}
			handler := newTestHandler(svc)
			handler.sessions = sessions
			handler.SetLoginRecorder(&loginRecorder{store: store, cache: cache})
			router := gin.New()
			router.GET("/auth/callback", handler.HandleAuthCallback)
			state := "valid-state"
			if scenario == "invalid state" {
				state = "wrong-state"
			}
			req := httptest.NewRequest(http.MethodGet, "/auth/callback?code=code&state="+state, nil)
			req.AddCookie(&http.Cookie{Name: cookieOAuthState, Value: "valid-state"})
			req.AddCookie(&http.Cookie{Name: cookiePKCEVerifier, Value: "verifier"})
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)

			recorded := scenario == "success" || scenario == "database failure"
			if (store.calls == 1) != recorded {
				t.Fatalf("login writes=%d, scenario=%s", store.calls, scenario)
			}
			if scenario == "success" {
				if store.user.ID != id || store.user.Username != "nurse.akello" {
					t.Fatalf("wrong user: %+v", store.user)
				}
				if len(cache.deleted) != 1 || cache.deleted[0] != "users:all" {
					t.Fatalf("stale users cache: %v", cache.deleted)
				}
			} else if len(cache.deleted) != 0 {
				t.Fatal("failed recording must not invalidate cache")
			}
			if scenario == "success" || scenario == "database failure" || scenario == "userinfo failure" {
				if res.Code != http.StatusTemporaryRedirect {
					t.Fatalf("login blocked: %d", res.Code)
				}
				assertSetCookiePresent(t, res, cookieSession)
			}
		})
	}
}

func TestRefreshAndProfileReadsDoNotRecordLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &fakeAuthService{
		getMeUser:     &keycloak.AuthUser{ID: uuid.NewString(), Username: "nurse.akello"},
		refreshTokens: &keycloak.TokenResponse{AccessToken: "refreshed-token", ExpiresIn: 60},
	}
	handler := newTestHandler(svc)
	handler.sessions = &fakeSessionStore{}
	store := &fakeLoginStore{}
	handler.SetLoginRecorder(NewLoginRecorder(store, nil))
	router := gin.New()
	router.GET("/auth/me", handler.HandleAuthGetMe)
	router.POST("/auth/refresh", handler.HandleAuthRefreshToken)
	for _, path := range []string{"/auth/me", "/auth/refresh"} {
		method := http.MethodGet
		if path == "/auth/refresh" {
			method = http.MethodPost
		}
		req := httptest.NewRequest(method, path, nil)
		req.AddCookie(&http.Cookie{Name: cookieAccessToken, Value: "access-token"})
		req.AddCookie(&http.Cookie{Name: cookieRefreshToken, Value: "refresh-token"})
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != http.StatusOK {
			t.Fatalf("%s status=%d", path, res.Code)
		}
	}
	if store.calls != 0 {
		t.Fatalf("ordinary activity recorded %d logins", store.calls)
	}
}
