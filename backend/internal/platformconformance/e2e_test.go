package platformconformance

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/lib/pq"
	platform "github.com/mohuganda/moh-sso-dashboard/backend/core/platform/client"
	"github.com/mohuganda/moh-sso-dashboard/backend/core/platform/conformance"
)

// Values from infra/compose/platform-conformance (fake CI fixtures).
const (
	application = "conformance-app"
	boundClient = "conformance-bound"
)

func clientToken(keycloak, realm, id, secret string, scopes ...string) conformance.TokenSource {
	return conformance.FromClient(&platform.ClientCredentials{
		TokenURL: keycloak + "/realms/" + realm + "/protocol/openid-connect/token",
		ClientID: id, ClientSecret: secret, Scopes: scopes,
	})
}

func TestPlatformConformanceE2E(t *testing.T) {
	portal := os.Getenv("PLATFORM_CONFORMANCE_PORTAL")
	if portal == "" {
		t.Skip("PLATFORM_CONFORMANCE_PORTAL is not set; run infra/scripts/test-platform-conformance.sh")
	}
	keycloak := os.Getenv("PLATFORM_CONFORMANCE_KEYCLOAK")
	db, err := sql.Open("postgres", os.Getenv("PLATFORM_CONFORMANCE_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("database: %v", err)
	}

	scopes := []string{"identity:read", "notifications:read", "notifications:write"}
	report, err := conformance.Run(ctx, conformance.Config{
		PortalURL: portal,
		AllowHTTP: true,
		Tokens: conformance.Tokens{
			Bound:         clientToken(keycloak, "moh-test", boundClient, "ci-fake-bound-secret", scopes...),
			Narrow:        clientToken(keycloak, "moh-test", "conformance-narrow", "ci-fake-narrow-secret", "identity:read", "notifications:read"),
			Unbound:       clientToken(keycloak, "moh-test", "conformance-unbound", "ci-fake-unbound-secret", scopes...),
			WrongAudience: clientToken(keycloak, "moh-test", "conformance-noaudience", "ci-fake-noaudience-secret", scopes...),
			WrongIssuer:   clientToken(keycloak, "conformance-other", "conformance-other-issuer", "ci-fake-other-secret", scopes...),
		},
		Expect: conformance.Expect{Application: application, ClientID: boundClient, Scopes: scopes, NotificationRecipient: "conformance@e2e.test"},
		Controls: conformance.Controls{
			SetBindingEnabled: func(ctx context.Context, enabled bool) error {
				_, err := db.ExecContext(ctx, `UPDATE ihp_application_identities SET enabled = $1, updated_at = now() WHERE oauth_client_id = $2`, enabled, boundClient)
				return err
			},
			SetApplicationActive: func(ctx context.Context, active bool) error {
				status := "suspended"
				if active {
					status = "active"
				}
				_, err := db.ExecContext(ctx, `UPDATE ihp_systems SET lifecycle_status = $1, enabled = $2, updated_at = now() WHERE client_id = $3`, status, active, application)
				return err
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, res := range report.Results {
		t.Logf("%-4s %-40s %s", res.Status, res.ID, res.Detail)
	}
	pass, fail, skip := report.Counts()
	t.Logf("%d passed, %d failed, %d skipped", pass, fail, skip)
	if report.Failed() {
		t.Fatal("platform API conformance failed")
	}
	// Only the user-token check is optional; email checks must run against SMTP.
	for _, res := range report.Results {
		switch res.ID {
		case conformance.IDAccessUser:
		default:
			if res.Status != conformance.Pass {
				t.Errorf("%s was %s (%s); the CI stack must exercise it", res.ID, res.Status, res.Detail)
			}
		}
	}
}

// Exercise the public SDK through both persistent queues and the real SMTP
// adapter. Mailpit captures messages locally; no external mail is sent.
func TestPlatformEmailDeliveryE2E(t *testing.T) {
	portal := os.Getenv("PLATFORM_CONFORMANCE_PORTAL")
	if portal == "" {
		t.Skip("run infra/scripts/test-platform-conformance.sh")
	}
	mailpit := os.Getenv("PLATFORM_CONFORMANCE_MAILPIT")
	if mailpit == "" {
		t.Fatal("SMTP capture URL is required")
	}
	keycloak := os.Getenv("PLATFORM_CONFORMANCE_KEYCLOAK")
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	client, err := platform.New(platform.Config{PortalURL: portal, Tokens: &platform.ClientCredentials{
		TokenURL: keycloak + "/realms/moh-test/protocol/openid-connect/token",
		ClientID: boundClient, ClientSecret: "ci-fake-bound-secret",
		Scopes: []string{"notifications:read", "notifications:write"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	key := fmt.Sprintf("smtp-e2e-%d", time.Now().UnixNano())
	message := platform.Notification{Title: key, Message: "External backend email delivery fixture.", Recipient: platform.Recipient{Email: "external-backend@e2e.test", Name: "External backend"}}
	submitted, err := client.Notify(ctx, key, message)
	if err != nil {
		t.Fatal(err)
	}
	replay, err := client.Notify(ctx, key, message)
	if err != nil || replay.ID != submitted.ID || !replay.Replayed {
		t.Fatalf("replay: %+v, %v", replay, err)
	}
	for {
		status, err := client.Notification(ctx, submitted.ID)
		if err != nil {
			t.Fatal(err)
		}
		if status.Status == "SENT" {
			break
		}
		if status.Status == "FAILED" || status.Status == "CANCELLED" {
			t.Fatalf("delivery failed: %+v", status)
		}
		select {
		case <-ctx.Done():
			t.Fatalf("SMTP delivery did not complete: %+v", status)
		case <-time.After(time.Second):
		}
	}
	// The API replay must not enqueue a second SMTP message. Match the unique
	// subject so conformance-suite messages do not affect this assertion.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, mailpit+"/api/v1/messages", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Mailpit: HTTP %d", resp.StatusCode)
	}
	var inbox struct {
		Messages []struct {
			ID      string
			Subject string
			From    struct{ Address string }
			To      []struct{ Address string }
		}
	}
	if err := json.NewDecoder(resp.Body).Decode(&inbox); err != nil {
		t.Fatal(err)
	}
	matches := 0
	for _, mail := range inbox.Messages {
		if mail.Subject != key {
			continue
		}
		matches++
		if mail.From.Address != "portal@conformance.test" || len(mail.To) != 1 || mail.To[0].Address != message.Recipient.Email {
			t.Fatalf("unexpected SMTP envelope: %+v", mail)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, mailpit+"/api/v1/message/"+mail.ID, nil)
		if err != nil {
			t.Fatal(err)
		}
		detail, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var content struct{ Text string }
		if detail.StatusCode != http.StatusOK {
			detail.Body.Close()
			t.Fatalf("Mailpit message: HTTP %d", detail.StatusCode)
		}
		err = json.NewDecoder(detail.Body).Decode(&content)
		detail.Body.Close()
		if err != nil || strings.TrimSuffix(content.Text, "\r\n") != message.Message {
			t.Fatalf("SMTP body: %q, %v", content.Text, err)
		}
	}
	if matches != 1 {
		t.Fatalf("received %d matching SMTP messages, want 1", matches)
	}
}
