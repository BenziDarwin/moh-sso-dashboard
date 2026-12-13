package sessions

import (
	"errors"

	"github.com/moh-sso-dashboard/internal/keycloak"
)

// ErrSessionNotFound: the session is not one of the user's own sessions.
var ErrSessionNotFound = errors.New("session not found")

type Service interface {
	GetUserSessions(userID string) ([]keycloak.Session, error)
	// LogoutUserSession ends one session, only if it belongs to the user.
	LogoutUserSession(userID, sessionID string) error
	// LogoutUser ends every session of the user.
	LogoutUser(userID string) error
}

type sessionService struct {
	sessionRepo Repository
}

func NewService(sessionRepo Repository) Service {
	return &sessionService{
		sessionRepo: sessionRepo,
	}
}

func (s *sessionService) GetUserSessions(userID string) ([]keycloak.Session, error) {
	sessions, err := s.sessionRepo.GetUserSessions(userID)
	if err != nil {
		return nil, err
	}
	return sessions, nil
}

func (s *sessionService) LogoutUserSession(userID, sessionID string) error {
	if userID == "" || sessionID == "" {
		return ErrSessionNotFound
	}
	sessions, err := s.sessionRepo.GetUserSessions(userID)
	if err != nil {
		return err
	}
	for _, session := range sessions {
		if session.ID == sessionID {
			return s.sessionRepo.LogoutSession(sessionID)
		}
	}
	return ErrSessionNotFound
}

func (s *sessionService) LogoutUser(userID string) error {
	return s.sessionRepo.LogoutUser(userID)
}
