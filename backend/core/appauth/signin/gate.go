package signin

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/mohuganda/moh-sso-dashboard/backend/core/platform/client"
)

// Refusal is why the Gate refused a sign-in. Its values are safe to show in
// the application's sign-in page (for example as ?sso_error=denied); they
// carry no detail.
type Refusal string

const (
	// RefuseInvalid: the token doesn't belong to this sign-in (wrong issuer,
	// nonce or audience, or no subject).
	RefuseInvalid Refusal = "invalid"
	// RefuseDenied: the person lacks the access role, or the portal says
	// they may not use the application now.
	RefuseDenied Refusal = "denied"
	// RefuseUnavailable: no eligible local account is linked to the person.
	RefuseUnavailable Refusal = "unavailable"
	// RefuseFailed: the portal or the account store could not answer.
	RefuseFailed Refusal = "failed"
)

// Errors an Accounts implementation returns.
var (
	// ErrNotLinked: no local account is linked to the issuer and subject.
	ErrNotLinked = errors.New("signin: identity not linked")
	// ErrIneligible: the linked account may not sign in (disabled, locked,
	// or no local role).
	ErrIneligible = errors.New("signin: account not eligible")
	// ErrRevoked: the ID token was issued at or before the account's last
	// session revocation, so a sign-in that straddled the revoke can't leave
	// a live session.
	ErrRevoked = errors.New("signin: sign-in issued before revocation")
)

// RoleClaim is the ID-token claim the portal's role mapper fills with the
// application's client roles, for example "clims_roles".
func RoleClaim(clientID string) string { return clientID + "_roles" }

// AccessRole is the application's portal access role, for example
// "clims_access".
func AccessRole(clientID string) string { return clientID + "_access" }

// IDToken is what the Gate needs from an ID token that the application's
// OIDC library has already verified (RS256 signature, iss, aud, exp).
type IDToken struct {
	Issuer          string
	Subject         string
	Audience        []string
	AuthorizedParty string // azp
	Nonce           string
	SessionID       string // sid, for back-channel logout
	IssuedAt        time.Time
	// Roles is the RoleClaim claim: the application's client roles.
	Roles []string
}

// Accounts finds the local account linked to a Keycloak identity. It returns
// the account ID, ErrNotLinked, ErrIneligible, ErrRevoked (issuedAt is at or
// before the account's last revocation), or another error for a failure. It must use only the link identity sync recorded: never email or
// username, never create or link an account.
type Accounts interface {
	SignInAccount(ctx context.Context, issuer, subject string, issuedAt time.Time) (accountID string, err error)
}

// AccountsFunc adapts a function to Accounts.
type AccountsFunc func(ctx context.Context, issuer, subject string, issuedAt time.Time) (string, error)

func (f AccountsFunc) SignInAccount(ctx context.Context, issuer, subject string, issuedAt time.Time) (string, error) {
	return f(ctx, issuer, subject, issuedAt)
}

// PortalAccess is the platform client's per-user access decision.
// *client.Client implements it.
type PortalAccess interface {
	Access(ctx context.Context, userToken, clientID string) (client.UserAccess, error)
}

var _ PortalAccess = (*client.Client)(nil)

// PortalScope is the scope the portal's access decision needs in the
// person's access token. Request it at sign-in when Gate.Portal is set.
const PortalScope = "identity:read"

// Gate decides whether a verified ID token may open a local account.
type Gate struct {
	// Issuer is the realm's public issuer, exactly as in the tokens.
	Issuer string
	// ClientID is the application's interactive Keycloak client.
	ClientID string
	// AccessRole defaults to AccessRole(ClientID).
	AccessRole string
	Accounts   Accounts
	// Portal, when set, is asked whether the person may use the application
	// right now: the token's role says what they held when Keycloak signed
	// them in, the portal knows whether access has since been removed. The
	// sign-in fails closed when the portal can't answer.
	Portal PortalAccess
	// OnError receives portal and account-store failures.
	OnError func(error)
}

// Admit checks the verified ID token against the flow's nonce, then the
// access role, the portal's decision and the linked account, in that order.
// accessToken is the person's access token, used only for the portal check.
// It returns the local account ID, or a Refusal.
func (g Gate) Admit(ctx context.Context, flow Flow, id IDToken, accessToken string) (string, Refusal) {
	role := g.AccessRole
	if role == "" {
		role = AccessRole(g.ClientID)
	}
	switch {
	case g.Issuer == "" || g.ClientID == "" || g.Accounts == nil:
		g.report(errors.New("signin: Gate needs Issuer, ClientID and Accounts"))
		return "", RefuseFailed
	case id.Issuer != g.Issuer, id.Subject == "", !flow.MatchNonce(id.Nonce),
		!slices.Contains(id.Audience, g.ClientID),
		id.AuthorizedParty != "" && id.AuthorizedParty != g.ClientID,
		len(id.Audience) > 1 && id.AuthorizedParty != g.ClientID:
		return "", RefuseInvalid
	case !slices.Contains(id.Roles, role):
		return "", RefuseDenied
	}
	if g.Portal != nil {
		access, err := g.Portal.Access(ctx, accessToken, g.ClientID)
		switch {
		case errors.Is(err, client.ErrForbidden), errors.Is(err, client.ErrUnauthorized):
			return "", RefuseDenied
		case err != nil:
			g.report(err)
			return "", RefuseFailed
		case access.Subject != id.Subject || !slices.Contains(access.Roles, role):
			return "", RefuseDenied
		}
	}
	accountID, err := g.Accounts.SignInAccount(ctx, g.Issuer, id.Subject, id.IssuedAt)
	switch {
	case errors.Is(err, ErrRevoked):
		return "", RefuseDenied
	case errors.Is(err, ErrNotLinked), errors.Is(err, ErrIneligible):
		return "", RefuseUnavailable
	case err != nil:
		g.report(err)
		return "", RefuseFailed
	case accountID == "":
		return "", RefuseUnavailable
	}
	return accountID, ""
}

func (g Gate) report(err error) {
	if g.OnError != nil {
		g.OnError(err)
	}
}
