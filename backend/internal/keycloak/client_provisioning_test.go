package keycloak

import "testing"

func TestSameURLSetIgnoresKeycloakOrder(t *testing.T) {
	sent := []string{"https://portals.health.go.ug/silent-check-sso.html", "https://portals.health.go.ug/apps/extensions/partners"}
	// The order Keycloak returned for the Partners Portal client.
	returned := []string{"https://portals.health.go.ug/apps/extensions/partners", "https://portals.health.go.ug/silent-check-sso.html"}
	if !sameURLSet(returned, sent) {
		t.Fatal("the same redirect URIs in another order must verify")
	}
	if sameURLSet(returned[:1], sent) {
		t.Fatal("a missing redirect URI must fail verification")
	}
	if sameURLSet(append(returned, "https://evil.example/callback"), sent) {
		t.Fatal("an extra redirect URI must fail verification")
	}
	if !sameURLSet(nil, []string{}) {
		t.Fatal("no URLs on either side must verify")
	}
	if sent[0] != "https://portals.health.go.ug/silent-check-sso.html" {
		t.Fatal("verification must not reorder the caller's slice")
	}
}
