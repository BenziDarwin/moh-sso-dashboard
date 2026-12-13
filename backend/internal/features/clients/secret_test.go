package clients

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/moh-sso-dashboard/internal/authz"
	"github.com/moh-sso-dashboard/internal/keycloak"
	"github.com/moh-sso-dashboard/internal/model"
)

type secretRepo struct {
	Repository
	client  model.Client
	rotated []uuid.UUID
}

func (r *secretRepo) GetClientByID(uuid.UUID) (*model.Client, error) { return &r.client, nil }
func (r *secretRepo) RegenerateClientSecret(_ context.Context, id uuid.UUID) (string, error) {
	r.rotated = append(r.rotated, id)
	return "new-secret-value", nil
}

func TestOnlyConfidentialClientsHaveTheirSecretRotated(t *testing.T) {
	id := uuid.New()
	for name, client := range map[string]model.Client{
		"public":      {ClientID: "portal", PublicClient: true},
		"bearer-only": {ClientID: "api", BearerOnly: true},
	} {
		repo := &secretRepo{client: client}
		if _, err := (&Service{repo: repo}).RotateClientSecret(context.Background(), id); !errors.Is(err, ErrClientHasNoSecret) {
			t.Fatalf("%s client: want ErrClientHasNoSecret, got %v", name, err)
		}
		if len(repo.rotated) != 0 {
			t.Fatalf("%s client: secret rotated", name)
		}
	}

	repo := &secretRepo{client: model.Client{ClientID: "clims"}}
	gin.SetMode(gin.TestMode)
	router := gin.New()
	protected := router.Group("/api/v1")
	protected.Use(func(c *gin.Context) {
		c.Set(authz.ContextKey, authz.Context{UserID: "admin", Permissions: []authz.Permission{authz.PermissionClientsWrite}})
	})
	RegisterProtectedRoutes(protected, &Handler{service: &Service{repo: repo}})
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/clients/"+id.String()+"/secret", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"secret":"new-secret-value"`) || !strings.Contains(w.Body.String(), `"clientId":"clims"`) {
		t.Fatalf("rotate: %d %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("the new secret may be cached")
	}
}

func TestRegenerateClientSecretCallsKeycloakWithTheClientUUID(t *testing.T) {
	id := uuid.New()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/realms/test/protocol/openid-connect/token" {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "fixture", "expires_in": 300})
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/admin/realms/test/clients/"+id.String()+"/client-secret" {
			_ = json.NewEncoder(w).Encode(map[string]string{"type": "secret", "value": "rotated"})
			return
		}
		t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	repo := &sqlcClientRepository{keycloakClient: keycloak.NewAdminClient(server.URL, "test", "fixture-admin", "fixture-secret")}
	secret, err := repo.RegenerateClientSecret(context.Background(), id)
	if err != nil || secret != "rotated" {
		t.Fatalf("secret %q, err %v", secret, err)
	}
}
