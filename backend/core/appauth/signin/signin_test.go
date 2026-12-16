package signin

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mohuganda/moh-sso-dashboard/backend/core/platform/client"
)

const issuer = "https://auth.example.org/realms/moh"

func TestFlowRoundTripAndChecks(t *testing.T) {
	f := NewFlow()
	if f.State == f.Nonce || len(f.Verifier) < 43 {
		t.Fatalf("weak flow %+v", f)
	}
	parsed, err := ParseFlow(f.String())
	if err != nil || parsed != f {
		t.Fatalf("round trip: %v %+v", err, parsed)
	}
	if !parsed.MatchState(f.State) || parsed.MatchState("other") || parsed.MatchState("") {
		t.Fatal("state match")
	}
	for _, bad := range []string{"", "a.b", "a..c", strings.Repeat("a", 600) + ".b.c"} {
		if _, err := ParseFlow(bad); !errors.Is(err, ErrInvalidFlow) {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestChallengeIsRFC7636S256(t *testing.T) {
	// RFC 7636 appendix B.
	f := Flow{Verifier: "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"}
	if got := f.Challenge(); got != "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM" {
		t.Fatalf("challenge %s", got)
	}
}

func TestAuthorizationURL(t *testing.T) {
	f := NewFlow()
	raw := AuthorizationURL(issuer+"/protocol/openid-connect/auth", "timesheets", "https://app.example.org/auth/sso", []string{"openid", PortalScope}, f)
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	for key, want := range map[string]string{"response_type": "code", "client_id": "timesheets", "state": f.State, "nonce": f.Nonce, "code_challenge": f.Challenge(), "code_challenge_method": "S256", "scope": "openid identity:read"} {
		if q.Get(key) != want {
			t.Fatalf("%s = %q, want %q", key, q.Get(key), want)
		}
	}
	if strings.Contains(raw, f.Verifier) {
		t.Fatal("verifier leaked into the URL")
	}
}

type fakePortal struct {
	access client.UserAccess
	err    error
}

func (p fakePortal) Access(context.Context, string, string) (client.UserAccess, error) {
	return p.access, p.err
}

func validToken(f Flow) IDToken {
	return IDToken{Issuer: issuer, Subject: "sub-1", Audience: []string{"timesheets"}, AuthorizedParty: "timesheets", Nonce: f.Nonce, IssuedAt: time.Now(), Roles: []string{"timesheets_access"}}
}

func gate(accountErr error) Gate {
	return Gate{Issuer: issuer, ClientID: "timesheets", Accounts: AccountsFunc(func(_ context.Context, iss, sub string, _ time.Time) (string, error) {
		if iss != issuer || sub != "sub-1" {
			return "", ErrNotLinked
		}
		return "42", accountErr
	})}
}

func TestGateAdmitsALinkedAccountWithTheAccessRole(t *testing.T) {
	f := NewFlow()
	if id, refusal := gate(nil).Admit(context.Background(), f, validToken(f), "access"); id != "42" || refusal != "" {
		t.Fatalf("got %q %q", id, refusal)
	}
}

func TestGateRefusals(t *testing.T) {
	f := NewFlow()
	for name, tc := range map[string]struct {
		mutate     func(*IDToken)
		accountErr error
		want       Refusal
	}{
		"other issuer":         {func(t *IDToken) { t.Issuer = "https://evil.example" }, nil, RefuseInvalid},
		"no subject":           {func(t *IDToken) { t.Subject = "" }, nil, RefuseInvalid},
		"wrong nonce":          {func(t *IDToken) { t.Nonce = "replayed" }, nil, RefuseInvalid},
		"other audience":       {func(t *IDToken) { t.Audience = []string{"other"} }, nil, RefuseInvalid},
		"other azp":            {func(t *IDToken) { t.AuthorizedParty = "other" }, nil, RefuseInvalid},
		"several aud, no azp":  {func(t *IDToken) { t.Audience = []string{"timesheets", "x"}; t.AuthorizedParty = "" }, nil, RefuseInvalid},
		"no access role":       {func(t *IDToken) { t.Roles = []string{"other_access"} }, nil, RefuseDenied},
		"not linked":           {func(t *IDToken) { t.Subject = "sub-2" }, nil, RefuseUnavailable},
		"ineligible":           {func(*IDToken) {}, ErrIneligible, RefuseUnavailable},
		"issued before revoke": {func(*IDToken) {}, ErrRevoked, RefuseDenied},
		"store failure":        {func(*IDToken) {}, errors.New("db down"), RefuseFailed},
	} {
		t.Run(name, func(t *testing.T) {
			id := validToken(f)
			tc.mutate(&id)
			if got, refusal := gate(tc.accountErr).Admit(context.Background(), f, id, "access"); got != "" || refusal != tc.want {
				t.Fatalf("got %q %q, want %q", got, refusal, tc.want)
			}
		})
	}
}

func TestGateAsksThePortalAndFailsClosed(t *testing.T) {
	f := NewFlow()
	for name, tc := range map[string]struct {
		portal fakePortal
		want   Refusal
	}{
		"allowed":       {fakePortal{access: client.UserAccess{Subject: "sub-1", Roles: []string{"timesheets_access"}}}, ""},
		"forbidden":     {fakePortal{err: client.ErrForbidden}, RefuseDenied},
		"role removed":  {fakePortal{access: client.UserAccess{Subject: "sub-1"}}, RefuseDenied},
		"other subject": {fakePortal{access: client.UserAccess{Subject: "sub-9", Roles: []string{"timesheets_access"}}}, RefuseDenied},
		"outage":        {fakePortal{err: client.ErrUnavailable}, RefuseFailed},
	} {
		t.Run(name, func(t *testing.T) {
			g := gate(nil)
			g.Portal = tc.portal
			if _, refusal := g.Admit(context.Background(), f, validToken(f), "access"); refusal != tc.want {
				t.Fatalf("got %q, want %q", refusal, tc.want)
			}
		})
	}
}

func TestGateWithoutConfigurationFails(t *testing.T) {
	f := NewFlow()
	if _, refusal := (Gate{}).Admit(context.Background(), f, validToken(f), ""); refusal != RefuseFailed {
		t.Fatalf("got %q", refusal)
	}
}
