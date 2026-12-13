package clients

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/moh-sso-dashboard/internal/keycloak"
)

type sessionsRepo struct {
	Repository
	sessions []keycloak.Session
	ended    []string
	failOn   string
}

func (r *sessionsRepo) ClientSessions(context.Context, uuid.UUID) ([]keycloak.Session, error) {
	return r.sessions, nil
}
func (r *sessionsRepo) EndSession(id string) error {
	if id == r.failOn {
		return errors.New("keycloak unavailable")
	}
	r.ended = append(r.ended, id)
	return nil
}

func TestClientSessionsAreListedAndEnded(t *testing.T) {
	repo := &sessionsRepo{failOn: "s3", sessions: []keycloak.Session{
		{ID: "s1", Username: "akello", IP: "10.0.0.5", Clients: map[string]string{"u2": "moh-portal", "u1": "clims"}},
		{ID: "s2", Username: "okello"},
		{ID: "s3", Username: "auma"},
	}}
	service := &Service{repo: repo}
	listed, err := service.ListClientSessions(context.Background(), uuid.New())
	if err != nil || len(listed) != 3 || listed[0].Username != "akello" || listed[0].IPAddress != "10.0.0.5" {
		t.Fatalf("listed %+v, err %v", listed, err)
	}
	if got := listed[0].Clients; len(got) != 2 || got[0] != "clims" || got[1] != "moh-portal" {
		t.Fatalf("applications not sorted: %v", got)
	}
	result, err := service.EndClientSessions(context.Background(), uuid.New())
	if err != nil || result.Ended != 2 || result.Failed != 1 || len(repo.ended) != 2 {
		t.Fatalf("result %+v, ended %v, err %v", result, repo.ended, err)
	}
}
