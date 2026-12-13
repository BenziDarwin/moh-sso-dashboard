package platform

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/moh-sso-dashboard/internal/http/response"
	"github.com/moh-sso-dashboard/internal/observability"
)

// ErrIdentityUsedBySync: the machine client is the application's identity
// sync client; remove the integration first.
var ErrIdentityUsedBySync = errors.New("the machine client is used by identity sync")

// IdentityRemoveInput says why a machine client is unbound.
type IdentityRemoveInput struct {
	Reason string `json:"reason" binding:"required"`
}

// RemoveIdentity unbinds a machine client from its application. The Keycloak
// client is untouched; without a binding it can no longer call the platform API.
func (r *PostgresRepository) RemoveIdentity(ctx context.Context, application, client, actor, reason string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var existing string
	if err := tx.QueryRowContext(ctx, `SELECT client_id FROM ihp_systems WHERE client_id = $1 FOR UPDATE`, application).Scan(&existing); err != nil {
		return err
	}
	var usedBySync bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM ihp_identity_sync_integrations WHERE sync_client_id = $1)`, client).Scan(&usedBySync); err != nil {
		return err
	}
	if usedBySync {
		return ErrIdentityUsedBySync
	}
	var scopes []byte
	err = tx.QueryRowContext(ctx, `DELETE FROM ihp_application_identities WHERE oauth_client_id = $1 AND application_client_id = $2
 RETURNING to_jsonb(scopes)`, client, application).Scan(&scopes)
	if err != nil {
		return err
	}
	details, err := json.Marshal(map[string]any{"clientId": client, "scopes": json.RawMessage(scopes), "reason": reason,
		"requestId": observability.RequestIDFromContext(ctx), "correlationId": observability.CorrelationIDFromContext(ctx)})
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO ihp_rbac_audit_events (actor_user_id, action, resource_type, resource_id, system_client_id, details)
 VALUES ($1, 'application.identity.removed', 'application_identity', $2, $3, $4::jsonb)`, actor, client, application, string(details)); err != nil {
		return err
	}
	return tx.Commit()
}

func (h *Handler) RemoveIdentity(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16384)
	var input IdentityRemoveInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, ErrInvalid)
		return
	}
	input.Reason = strings.TrimSpace(input.Reason)
	if input.Reason == "" || len(input.Reason) > 2000 {
		fail(c, ErrInvalid)
		return
	}
	err := h.Repository.RemoveIdentity(c.Request.Context(), c.Param("clientId"), c.Param("oauthClientId"), c.GetString("user_id"), input.Reason)
	switch {
	case errors.Is(err, ErrIdentityUsedBySync):
		response.Fail(c, http.StatusConflict, "IDENTITY_USED_BY_SYNC", "This machine client is the application's identity sync client. Remove identity sync first.")
		return
	case errors.Is(err, sql.ErrNoRows):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "No such machine client is bound to this application.")
		return
	case err != nil:
		fail(c, err)
		return
	}
	response.OK(c, http.StatusOK, gin.H{"applicationId": c.Param("clientId"), "clientId": c.Param("oauthClientId"), "removed": true})
}
