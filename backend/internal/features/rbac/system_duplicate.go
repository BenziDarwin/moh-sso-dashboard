package rbac

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
	"github.com/moh-sso-dashboard/internal/http/response"
)

// ErrSystemExists: an application with the new client ID is already registered.
var ErrSystemExists = errors.New("an application with this client ID is already registered")

var duplicateClientID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]{0,99}$`)

// DuplicateSystemInput names the copy.
type DuplicateSystemInput struct {
	ClientID    string `json:"clientId"`
	DisplayName string `json:"displayName"`
}

// DuplicateSystem registers a copy of an application under a new client ID:
// its settings, system roles with their permissions, and access roles. The copy
// starts registered and disabled, without a manifest, group grants, machine
// clients or identity sync, and needs its own Keycloak client.
func (s *Service) DuplicateSystem(ctx context.Context, sourceClientID string, input DuplicateSystemInput, actor string) (SystemDetail, error) {
	input.ClientID = strings.TrimSpace(input.ClientID)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	if !duplicateClientID.MatchString(input.ClientID) {
		return SystemDetail{}, fmt.Errorf("%w: clientId must be 1–100 letters, digits, '.', '_', ':' or '-'", ErrInvalidInput)
	}
	if input.ClientID == sourceClientID {
		return SystemDetail{}, fmt.Errorf("%w: the copy needs a new client ID", ErrInvalidInput)
	}
	if input.DisplayName == "" || len(input.DisplayName) > 200 {
		return SystemDetail{}, fmt.Errorf("%w: displayName must be 1–200 characters", ErrInvalidInput)
	}
	repository, ok := s.repository.(systemDuplicator)
	if !ok {
		return SystemDetail{}, fmt.Errorf("duplicating applications is unavailable")
	}
	if err := repository.DuplicateSystem(ctx, sourceClientID, input, actor); err != nil {
		return SystemDetail{}, err
	}
	return s.repository.GetSystem(ctx, input.ClientID)
}

type systemDuplicator interface {
	DuplicateSystem(ctx context.Context, sourceClientID string, input DuplicateSystemInput, actor string) error
}

func (r *postgresRepository) DuplicateSystem(ctx context.Context, sourceClientID string, input DuplicateSystemInput, actor string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `SELECT set_config('ihp.actor_user_id', $1, true)`, actor); err != nil {
		return err
	}
	var sourceID, copyID string
	if err := tx.QueryRowContext(ctx, `SELECT id::text FROM ihp_systems WHERE client_id = $1 FOR SHARE`, sourceClientID).Scan(&sourceID); err != nil {
		return err
	}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO ihp_systems (
			client_id, display_name, description, icon, launch_url, category, owner_team, owner_name,
			owner_email, support_url, documentation_url, environment, criticality,
			system_type, display_in_launcher, display_in_sidenav, launch_mode, enabled, sort_order, metadata,
			integration_type, contract_version, lifecycle_status, lifecycle_managed
		)
		SELECT $2, $3, description, icon, launch_url, category, owner_team, owner_name,
			owner_email, support_url, documentation_url, environment, criticality,
			system_type, display_in_launcher, display_in_sidenav, launch_mode, false, sort_order, metadata - 'applicationManifest',
			integration_type, contract_version, 'registered', true
		FROM ihp_systems WHERE id = $1::uuid
		RETURNING id::text`, sourceID, input.ClientID, input.DisplayName).Scan(&copyID)
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23505" {
		return ErrSystemExists
	}
	if err != nil {
		return err
	}
	var roles, permissions, accessRoles int64
	result, err := tx.ExecContext(ctx, `
		INSERT INTO ihp_system_roles (system_id, role_name, display_name, description, enabled, metadata, service_only)
		SELECT $2::uuid, role_name, display_name, description, enabled, metadata, service_only
		FROM ihp_system_roles WHERE system_id = $1::uuid`, sourceID, copyID)
	if err != nil {
		return err
	}
	roles, _ = result.RowsAffected()
	result, err = tx.ExecContext(ctx, `
		INSERT INTO ihp_system_role_permissions (system_role_id, permission_id)
		SELECT copy.id, granted.permission_id
		FROM ihp_system_roles source
		JOIN ihp_system_role_permissions granted ON granted.system_role_id = source.id
		JOIN ihp_system_roles copy ON copy.system_id = $2::uuid AND copy.role_name = source.role_name
		WHERE source.system_id = $1::uuid`, sourceID, copyID)
	if err != nil {
		return err
	}
	permissions, _ = result.RowsAffected()
	result, err = tx.ExecContext(ctx, `
		INSERT INTO ihp_system_access_roles (system_id, role_name)
		SELECT $2::uuid, role_name FROM ihp_system_access_roles WHERE system_id = $1::uuid`, sourceID, copyID)
	if err != nil {
		return err
	}
	accessRoles, _ = result.RowsAffected()
	details, err := json.Marshal(map[string]any{"source": sourceClientID, "displayName": input.DisplayName,
		"roles": roles, "rolePermissions": permissions, "accessRoles": accessRoles})
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO ihp_rbac_audit_events (actor_user_id, action, resource_type, resource_id, system_client_id, details)
		VALUES (NULLIF($1, ''), 'system.duplicated', 'system', $2, $3, $4::jsonb)`, actor, copyID, input.ClientID, string(details)); err != nil {
		return err
	}
	return tx.Commit()
}

func (h *Handler) DuplicateSystem(c *gin.Context) {
	var input DuplicateSystemInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_PAYLOAD", "clientId and displayName are required")
		return
	}
	detail, err := h.service.DuplicateSystem(c.Request.Context(), c.Param("clientId"), input, c.GetString("user_id"))
	switch {
	case errors.Is(err, ErrSystemExists):
		response.Fail(c, http.StatusConflict, "SYSTEM_EXISTS", "An application with this client ID is already registered.")
		return
	case errors.Is(err, sql.ErrNoRows):
		response.Fail(c, http.StatusNotFound, "SYSTEM_NOT_FOUND", "The application to copy was not found.")
		return
	case err != nil:
		writeError(c, err, "DUPLICATE_SYSTEM_FAILED")
		return
	}
	response.OK(c, http.StatusCreated, detail)
}
