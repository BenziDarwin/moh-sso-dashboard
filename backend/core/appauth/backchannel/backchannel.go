// Package backchannel serves OpenID Connect Back-Channel Logout 1.0 for an
// application signed in through the MoH Integrated Health Portal's Keycloak.
//
// When a Keycloak session ends (the person signs out of the portal, an
// administrator ends the session, or it times out), Keycloak POSTs a signed
// logout token to the client's back-channel logout URL. The Handler checks
// the token as the specification requires and asks the application to end
// the sessions it names.
//
// The application supplies two things: a [TokenVerifier] that checks the
// token's RS256 signature with its own OIDC library, and a [Revoker] that
// ends its local sessions. The package uses only the standard library.
//
// Keycloak client settings: "Backchannel logout URL" set to the route the
// Handler is mounted on, and "Backchannel logout session required" on, so
// the token names the Keycloak session (sid) rather than only the person.
package backchannel

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// Event is the event a logout token must carry.
const Event = "http://schemas.openid.net/event/backchannel-logout"

// Keycloak sends the logout token as the session ends, so a token issued
// longer ago than MaxAge, or further ahead than Skew, is refused.
const (
	MaxAge = 5 * time.Minute
	Skew   = time.Minute
)

const maxBodyBytes = 16 << 10

// ErrInvalidToken reports a logout token that fails verification.
var ErrInvalidToken = errors.New("backchannel: invalid logout token")

// Claims are a logout token's claims, after the TokenVerifier has checked
// its signature. Events holds the names of the token's events claim.
type Claims struct {
	Issuer    string
	Audience  []string
	Subject   string
	SessionID string
	JTI       string
	IssuedAt  time.Time
	Events    []string
	// HasNonce is true when the token carries a nonce claim. A logout token
	// must not, so an ID token can't be passed off as one.
	HasNonce bool
}

// TokenVerifier checks a logout token's RS256 signature against the realm's
// keys and returns its claims. It must not require exp: a logout token need
// not carry one, and Handler checks iat instead. Any error is a 400.
type TokenVerifier interface {
	VerifyLogoutToken(ctx context.Context, rawToken string) (Claims, error)
}

// TokenVerifierFunc adapts a function to TokenVerifier.
type TokenVerifierFunc func(ctx context.Context, rawToken string) (Claims, error)

func (f TokenVerifierFunc) VerifyLogoutToken(ctx context.Context, rawToken string) (Claims, error) {
	return f(ctx, rawToken)
}

// Revoker ends the application's sessions for a logout token: every session
// started from the Keycloak session sessionID when it is set, otherwise every
// session of the account linked to issuer and subject. Return nil when
// nothing matched. Sessions must be unusable before it returns.
type Revoker interface {
	RevokeBackchannelLogout(ctx context.Context, issuer, subject, sessionID string) error
}

// RevokerFunc adapts a function to Revoker.
type RevokerFunc func(ctx context.Context, issuer, subject, sessionID string) error

func (f RevokerFunc) RevokeBackchannelLogout(ctx context.Context, issuer, subject, sessionID string) error {
	return f(ctx, issuer, subject, sessionID)
}

// ReplayStore remembers logout token IDs so a captured token can't be
// replayed. Reserve records jti and reports whether it was new; Release
// forgets it so a retry after a failed revoke can use the same token.
type ReplayStore interface {
	Reserve(jti string, forgetAfter time.Time) bool
	Release(jti string)
}

// Config configures a Handler.
type Config struct {
	// Issuer is the realm's public issuer, exactly as in the tokens.
	Issuer string
	// ClientIDs are the application's Keycloak clients whose sessions this
	// handler ends. A token's aud must contain one of them.
	ClientIDs []string
	Verifier  TokenVerifier
	Revoker   Revoker
	// Replay defaults to a per-process memory store. With several replicas a
	// replay to another replica would only repeat a logout.
	Replay ReplayStore
	// OnError receives revoke failures; details never reach the caller.
	OnError func(error)
	// Now defaults to time.Now.
	Now func() time.Time
}

// Handler answers Keycloak's back-channel logout POST: 200 once the sessions
// are ended (also when none matched), 400 for a token that fails
// verification or was already used, and 500 when the sessions could not be
// ended, which Keycloak reports as a failed logout.
type Handler struct {
	cfg Config
}

// New checks cfg and returns a Handler.
func New(cfg Config) (*Handler, error) {
	cfg.Issuer = strings.TrimSpace(cfg.Issuer)
	if cfg.Issuer == "" || len(cfg.ClientIDs) == 0 || slices.Contains(cfg.ClientIDs, "") || cfg.Verifier == nil || cfg.Revoker == nil {
		return nil, errors.New("backchannel: Issuer, ClientIDs, Verifier and Revoker are required")
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Replay == nil {
		store := NewMemoryReplayStore()
		store.now = cfg.Now // forget token IDs on the same clock that checks iat
		cfg.Replay = store
	}
	return &Handler{cfg: cfg}, nil
}

// Check applies the specification's rules to verified claims: issued by the
// realm for one of the clients, recent, carrying the back-channel event and a
// jti, naming a subject or a session, and carrying no nonce.
func (h *Handler) Check(claims Claims) error {
	now := h.cfg.Now()
	audience := slices.ContainsFunc(claims.Audience, func(aud string) bool { return slices.Contains(h.cfg.ClientIDs, aud) })
	switch {
	case claims.Issuer != h.cfg.Issuer, !audience,
		!slices.Contains(claims.Events, Event), claims.HasNonce, claims.JTI == "",
		claims.Subject == "" && claims.SessionID == "",
		claims.IssuedAt.IsZero(), claims.IssuedAt.Before(now.Add(-MaxAge)), claims.IssuedAt.After(now.Add(Skew)):
		return ErrInvalidToken
	}
	return nil
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, "invalid_request", "use POST")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := r.ParseForm(); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid form")
		return
	}
	raw := strings.TrimSpace(r.PostForm.Get("logout_token"))
	if raw == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid logout token")
		return
	}
	claims, err := h.cfg.Verifier.VerifyLogoutToken(r.Context(), raw)
	if err != nil || h.Check(claims) != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid logout token")
		return
	}
	if !h.cfg.Replay.Reserve(claims.JTI, claims.IssuedAt.Add(MaxAge+Skew)) {
		writeError(w, http.StatusBadRequest, "invalid_request", "logout token already used")
		return
	}
	if err := h.cfg.Revoker.RevokeBackchannelLogout(r.Context(), claims.Issuer, claims.Subject, claims.SessionID); err != nil {
		h.cfg.Replay.Release(claims.JTI)
		if h.cfg.OnError != nil {
			h.cfg.OnError(err)
		}
		writeError(w, http.StatusInternalServerError, "server_error", "")
		return
	}
	w.WriteHeader(http.StatusOK)
}

func writeError(w http.ResponseWriter, status int, code, description string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	body := `{"error":"` + code + `"`
	if description != "" {
		body += `,"error_description":"` + description + `"`
	}
	_, _ = w.Write([]byte(body + "}"))
}

// MemoryReplayStore is a per-process ReplayStore.
type MemoryReplayStore struct {
	mu   sync.Mutex
	seen map[string]time.Time
	now  func() time.Time
}

// NewMemoryReplayStore returns an empty MemoryReplayStore.
func NewMemoryReplayStore() *MemoryReplayStore {
	return &MemoryReplayStore{seen: map[string]time.Time{}, now: time.Now}
}

func (m *MemoryReplayStore) Reserve(jti string, forgetAfter time.Time) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	for id, until := range m.seen {
		if now.After(until) {
			delete(m.seen, id)
		}
	}
	if _, used := m.seen[jti]; used {
		return false
	}
	m.seen[jti] = forgetAfter
	return true
}

func (m *MemoryReplayStore) Release(jti string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.seen, jti)
}
