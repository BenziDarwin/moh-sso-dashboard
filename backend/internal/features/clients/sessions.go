package clients

import (
	"context"
	"fmt"
	"net/http"
	"sort"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/moh-sso-dashboard/internal/http/response"
)

// ClientSession is one sign-in session that used the client.
type ClientSession struct {
	ID         string   `json:"id"`
	UserID     string   `json:"userId"`
	Username   string   `json:"username"`
	IPAddress  string   `json:"ipAddress"`
	Start      int64    `json:"start"`
	LastAccess int64    `json:"lastAccess"`
	Clients    []string `json:"clients"`
}

// EndedSessions reports how many of the client's sessions were ended.
type EndedSessions struct {
	Ended  int `json:"ended"`
	Failed int `json:"failed"`
}

func (s *Service) ListClientSessions(ctx context.Context, id uuid.UUID) ([]ClientSession, error) {
	sessions, err := s.repo.ClientSessions(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]ClientSession, 0, len(sessions))
	for _, session := range sessions {
		clients := make([]string, 0, len(session.Clients))
		for _, clientID := range session.Clients {
			clients = append(clients, clientID)
		}
		sort.Strings(clients)
		out = append(out, ClientSession{ID: session.ID, UserID: session.UserID, Username: session.Username, IPAddress: session.IP,
			Start: session.Start, LastAccess: session.LastAccess, Clients: clients})
	}
	return out, nil
}

// EndClientSessions ends every session that used the client. A session spans
// every application it signed in to, so those users are signed out of all of them.
func (s *Service) EndClientSessions(ctx context.Context, id uuid.UUID) (EndedSessions, error) {
	sessions, err := s.repo.ClientSessions(ctx, id)
	if err != nil {
		return EndedSessions{}, fmt.Errorf("list client sessions: %w", err)
	}
	var result EndedSessions
	for _, session := range sessions {
		if err := s.repo.EndSession(session.ID); err != nil {
			result.Failed++
			continue
		}
		result.Ended++
	}
	return result, nil
}

func (h *Handler) ListClientSessions(c *gin.Context) {
	id, err := parseClientUUIDParam(c)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_UUID", "Invalid client ID")
		return
	}
	sessions, err := h.service.ListClientSessions(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list the client's sessions")
		return
	}
	response.OK(c, http.StatusOK, sessions)
}

func (h *Handler) EndClientSessions(c *gin.Context) {
	id, err := parseClientUUIDParam(c)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_UUID", "Invalid client ID")
		return
	}
	result, err := h.service.EndClientSessions(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to end the client's sessions")
		return
	}
	h.audit(c, "client.sessions_ended", map[string]any{"client_id": id.String(), "ended": result.Ended, "failed": result.Failed})
	response.OK(c, http.StatusOK, result)
}
