package auth

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"

	"github.com/google/uuid"
	"github.com/moh-sso-dashboard/internal/cache"
	db "github.com/moh-sso-dashboard/internal/db/sqlc"
	"github.com/moh-sso-dashboard/internal/keycloak"
)

// LoginRecorder persists successful portal sign-ins, independently of token refreshes.
type LoginRecorder interface {
	RecordLogin(context.Context, *keycloak.AuthUser) error
}

type loginStore interface {
	RecordUserLogin(context.Context, db.RecordUserLoginParams) error
}

type loginCache interface {
	Del(context.Context, string) error
}

type loginRecorder struct {
	store loginStore
	cache loginCache
}

func NewLoginRecorder(store loginStore, userCache *cache.RedisCache) LoginRecorder {
	recorder := &loginRecorder{store: store}
	if userCache != nil {
		recorder.cache = userCache
	}
	return recorder
}

func (r *loginRecorder) RecordLogin(ctx context.Context, user *keycloak.AuthUser) error {
	if user == nil {
		return fmt.Errorf("login user is missing")
	}
	id, err := uuid.Parse(user.ID)
	if err != nil || id == uuid.Nil || strings.TrimSpace(user.Username) == "" {
		return fmt.Errorf("login user identity is invalid")
	}
	if err := r.store.RecordUserLogin(ctx, db.RecordUserLoginParams{
		ID: id, Username: user.Username, Email: user.Email,
		FirstName: sql.NullString{String: user.FirstName, Valid: user.FirstName != ""},
		LastName:  sql.NullString{String: user.LastName, Valid: user.LastName != ""},
		Enabled:   sql.NullBool{Bool: user.Enabled, Valid: true},
	}); err != nil {
		return fmt.Errorf("record user login: %w", err)
	}
	if r.cache != nil {
		return r.cache.Del(ctx, "users:all")
	}
	return nil
}

func (h *Handler) SetLoginRecorder(recorder LoginRecorder) {
	h.loginRecorder = recorder
}

func (h *Handler) recordLogin(ctx context.Context, accessToken string) {
	if h.loginRecorder == nil {
		return
	}
	user, err := h.authService.GetMe(accessToken)
	if err != nil {
		log.Printf("[AUTH LOGIN] last login recording failed: %v", err)
		return
	}
	if err := h.loginRecorder.RecordLogin(ctx, user); err != nil {
		log.Printf("[AUTH LOGIN] last login recording failed: %v", err)
	}
}
