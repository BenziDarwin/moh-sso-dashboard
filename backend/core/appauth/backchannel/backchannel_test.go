package backchannel

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

const issuer = "https://auth.example.org/realms/moh"

var now = time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

func validClaims() Claims {
	return Claims{Issuer: issuer, Audience: []string{"timesheets"}, Subject: "sub-1", SessionID: "sid-1", JTI: "jti-1", IssuedAt: now.Add(-time.Minute), Events: []string{Event}}
}

type revoked struct{ issuer, subject, sid string }

func newHandler(t *testing.T, claims Claims, revokeErr error) (*Handler, *[]revoked) {
	t.Helper()
	var calls []revoked
	h, err := New(Config{
		Issuer:    issuer,
		ClientIDs: []string{"timesheets"},
		Verifier: TokenVerifierFunc(func(_ context.Context, raw string) (Claims, error) {
			if raw != "signed" {
				return Claims{}, errors.New("bad signature")
			}
			return claims, nil
		}),
		Revoker: RevokerFunc(func(_ context.Context, iss, sub, sid string) error {
			calls = append(calls, revoked{iss, sub, sid})
			return revokeErr
		}),
		Now: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	return h, &calls
}

func post(h http.Handler, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/backchannel-logout", strings.NewReader(url.Values{"logout_token": {token}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	return res
}

func TestLogoutEndsSessionsOnceAndRefusesReplay(t *testing.T) {
	h, calls := newHandler(t, validClaims(), nil)
	if res := post(h, "signed"); res.Code != http.StatusOK || res.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("first: %d %v", res.Code, res.Header())
	}
	if len(*calls) != 1 || (*calls)[0] != (revoked{issuer, "sub-1", "sid-1"}) {
		t.Fatalf("revoked %v", *calls)
	}
	if res := post(h, "signed"); res.Code != http.StatusBadRequest || !strings.Contains(res.Body.String(), "already used") {
		t.Fatalf("replay: %d %s", res.Code, res.Body)
	}
}

func TestLogoutTokenRules(t *testing.T) {
	for name, mutate := range map[string]func(*Claims){
		"other issuer":    func(c *Claims) { c.Issuer = "https://evil.example/realms/moh" },
		"other audience":  func(c *Claims) { c.Audience = []string{"other"} },
		"no event":        func(c *Claims) { c.Events = nil },
		"has nonce":       func(c *Claims) { c.HasNonce = true },
		"no jti":          func(c *Claims) { c.JTI = "" },
		"no sub or sid":   func(c *Claims) { c.Subject, c.SessionID = "", "" },
		"no iat":          func(c *Claims) { c.IssuedAt = time.Time{} },
		"too old":         func(c *Claims) { c.IssuedAt = now.Add(-MaxAge - time.Second) },
		"from the future": func(c *Claims) { c.IssuedAt = now.Add(Skew + time.Second) },
	} {
		t.Run(name, func(t *testing.T) {
			claims := validClaims()
			mutate(&claims)
			h, calls := newHandler(t, claims, nil)
			if res := post(h, "signed"); res.Code != http.StatusBadRequest || len(*calls) != 0 {
				t.Fatalf("got %d, revoked %v", res.Code, *calls)
			}
		})
	}
}

func TestSubjectOnlyAndSessionOnlyTokensAreAccepted(t *testing.T) {
	for _, mutate := range []func(*Claims){func(c *Claims) { c.SessionID = "" }, func(c *Claims) { c.Subject = "" }} {
		claims := validClaims()
		mutate(&claims)
		h, _ := newHandler(t, claims, nil)
		if res := post(h, "signed"); res.Code != http.StatusOK {
			t.Fatalf("got %d", res.Code)
		}
	}
}

func TestUnverifiableTokenAndWrongMethod(t *testing.T) {
	h, calls := newHandler(t, validClaims(), nil)
	if res := post(h, "forged"); res.Code != http.StatusBadRequest {
		t.Fatalf("forged: %d", res.Code)
	}
	if res := post(h, ""); res.Code != http.StatusBadRequest {
		t.Fatalf("empty: %d", res.Code)
	}
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/", nil))
	if res.Code != http.StatusMethodNotAllowed || len(*calls) != 0 {
		t.Fatalf("GET: %d", res.Code)
	}
}

func TestFailedRevokeLetsKeycloakRetryWithTheSameToken(t *testing.T) {
	var reported error
	h, calls := newHandler(t, validClaims(), errors.New("database down"))
	h.cfg.OnError = func(err error) { reported = err }
	if res := post(h, "signed"); res.Code != http.StatusInternalServerError || strings.Contains(res.Body.String(), "database") {
		t.Fatalf("got %d %s", res.Code, res.Body)
	}
	if reported == nil {
		t.Fatal("error not reported")
	}
	h.cfg.Revoker = RevokerFunc(func(context.Context, string, string, string) error { return nil })
	if res := post(h, "signed"); res.Code != http.StatusOK || len(*calls) != 1 {
		t.Fatalf("retry: %d", res.Code)
	}
}

func TestNewRequiresConfiguration(t *testing.T) {
	if _, err := New(Config{Issuer: issuer}); err == nil {
		t.Fatal("accepted incomplete config")
	}
}
