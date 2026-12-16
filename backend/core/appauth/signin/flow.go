// Package signin holds the parts of portal sign-in that every application
// connected to the MoH Integrated Health Portal needs, so none writes them
// again: the authorization-code flow's state, nonce and PKCE values, and the
// Gate that decides whether a verified ID token may open a local account.
//
// The application keeps its OIDC library (for the token exchange and the ID
// token's signature, iss, aud and exp checks), its accounts and its sessions.
// The package uses only the standard library.
//
// The rules come from the identity-sync contract's browser sign-in
// requirements: sign in only when the application role claim holds the
// access role and the verified issuer and subject are linked to an eligible
// local account; never link or create accounts during sign-in.
package signin

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/url"
	"strings"
)

// FlowMaxAge is how long, in seconds, a flow cookie should live: the time a
// person has to finish signing in at Keycloak.
const FlowMaxAge = 300

// ErrInvalidFlow reports a flow cookie that is missing or malformed.
var ErrInvalidFlow = errors.New("signin: invalid flow")

// Flow holds one sign-in attempt's secrets. Keep it in an HttpOnly, Secure,
// SameSite=Lax cookie scoped to the callback path between the redirect to
// Keycloak and the callback; clear it in the callback whatever the outcome.
type Flow struct {
	State    string
	Nonce    string
	Verifier string // PKCE code verifier
}

// NewFlow returns a Flow with 256-bit random values.
func NewFlow() Flow {
	return Flow{State: random(), Nonce: random(), Verifier: random()}
}

func random() string {
	var b [32]byte
	_, _ = rand.Read(b[:]) // never fails: see crypto/rand.Read
	return base64.RawURLEncoding.EncodeToString(b[:])
}

// Challenge is the PKCE S256 code challenge for the flow's verifier.
func (f Flow) Challenge() string {
	sum := sha256.Sum256([]byte(f.Verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// String encodes the flow as a cookie value.
func (f Flow) String() string {
	return f.State + "." + f.Nonce + "." + f.Verifier
}

// ParseFlow decodes a cookie value made by Flow.String.
func ParseFlow(value string) (Flow, error) {
	parts := strings.Split(value, ".")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" || len(value) > 512 {
		return Flow{}, ErrInvalidFlow
	}
	return Flow{State: parts[0], Nonce: parts[1], Verifier: parts[2]}, nil
}

// MatchState reports, in constant time, whether the callback's state is the
// flow's.
func (f Flow) MatchState(state string) bool {
	return f.State != "" && subtle.ConstantTimeCompare([]byte(f.State), []byte(state)) == 1
}

// MatchNonce reports, in constant time, whether the ID token's nonce is the
// flow's.
func (f Flow) MatchNonce(nonce string) bool {
	return f.Nonce != "" && subtle.ConstantTimeCompare([]byte(f.Nonce), []byte(nonce)) == 1
}

// AuthorizationURL is the Keycloak authorization request for the flow: the
// authorization-code flow with PKCE S256, state and nonce. scopes must
// include "openid".
func AuthorizationURL(authorizationEndpoint, clientID, redirectURI string, scopes []string, f Flow) string {
	query := url.Values{
		"response_type":         {"code"},
		"client_id":             {clientID},
		"redirect_uri":          {redirectURI},
		"scope":                 {strings.Join(scopes, " ")},
		"state":                 {f.State},
		"nonce":                 {f.Nonce},
		"code_challenge":        {f.Challenge()},
		"code_challenge_method": {"S256"},
	}
	separator := "?"
	if strings.Contains(authorizationEndpoint, "?") {
		separator = "&"
	}
	return authorizationEndpoint + separator + query.Encode()
}
