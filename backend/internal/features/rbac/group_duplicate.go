package rbac

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
	"github.com/moh-sso-dashboard/internal/http/response"
)

// ErrGroupExists: a group with the new path is already registered.
var ErrGroupExists = errors.New("a group with this path is already registered")

// DuplicateGroupInput names the copy.
type DuplicateGroupInput struct {
	Path        string `json:"path"`
	DisplayName string `json:"displayName"`
}

type groupDuplicator interface {
	DuplicateGroup(ctx context.Context, sourceID string, path, name, displayName string, actor string) (string, error)
}

// DuplicateGroup registers a copy of a group under a new path with the same
// realm roles, application roles and permissions, and no members. Like any
// group, it needs a Keycloak group at that path before members can be synced.
func (s *Service) DuplicateGroup(ctx context.Context, sourceID string, input DuplicateGroupInput, actor string) (Group, error) {
	path := strings.TrimSpace(input.Path)
	if path != "" && !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	name := parts[len(parts)-1]
	if name == "" || len(path) > 255 || strings.Contains(path, "//") {
		return Group{}, fmt.Errorf("%w: path must name a group, such as /district-health-officers", ErrInvalidInput)
	}
	displayName := strings.TrimSpace(input.DisplayName)
	if len(displayName) > 200 {
		return Group{}, fmt.Errorf("%w: displayName is limited to 200 characters", ErrInvalidInput)
	}
	repository, ok := s.repository.(groupDuplicator)
	if !ok {
		return Group{}, fmt.Errorf("duplicating groups is unavailable")
	}
	id, err := repository.DuplicateGroup(ctx, strings.TrimSpace(sourceID), path, name, displayName, actor)
	if err != nil {
		return Group{}, err
	}
	return s.repository.GetGroup(ctx, id)
}

func (r *postgresRepository) DuplicateGroup(ctx context.Context, sourceID string, path, name, displayName string, actor string) (string, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var sourcePath, copyID string
	if err := tx.QueryRowContext(ctx, `SELECT path FROM ihp_rbac_groups WHERE id::text = $1 FOR SHARE`, sourceID).Scan(&sourcePath); err != nil {
		return "", err
	}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO ihp_rbac_groups (path, name, display_name, description, enabled, metadata)
		SELECT $2, $3, COALESCE(NULLIF($4, ''), display_name), description, enabled, metadata
		FROM ihp_rbac_groups WHERE id::text = $1
		RETURNING id::text`, sourceID, path, name, displayName).Scan(&copyID)
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23505" {
		return "", ErrGroupExists
	}
	if err != nil {
		return "", err
	}
	counts := map[string]int64{}
	for key, query := range map[string]string{
		"realmRoles":  `INSERT INTO ihp_rbac_group_realm_roles (group_id, realm_role) SELECT $2::uuid, realm_role FROM ihp_rbac_group_realm_roles WHERE group_id::text = $1`,
		"systemRoles": `INSERT INTO ihp_rbac_group_system_roles (group_id, system_role_id) SELECT $2::uuid, system_role_id FROM ihp_rbac_group_system_roles WHERE group_id::text = $1`,
		"permissions": `INSERT INTO ihp_rbac_group_permissions (group_id, permission_id) SELECT $2::uuid, permission_id FROM ihp_rbac_group_permissions WHERE group_id::text = $1`,
	} {
		result, err := tx.ExecContext(ctx, query, sourceID, copyID)
		if err != nil {
			return "", err
		}
		counts[key], _ = result.RowsAffected()
	}
	details, err := json.Marshal(map[string]any{"source": sourcePath, "sourceId": sourceID, "path": path,
		"realmRoles": counts["realmRoles"], "systemRoles": counts["systemRoles"], "permissions": counts["permissions"]})
	if err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO ihp_rbac_audit_events (actor_user_id, action, resource_type, resource_id, details)
		VALUES (NULLIF($1, ''), 'group.duplicated', 'group', $2, $3::jsonb)`, actor, copyID, string(details)); err != nil {
		return "", err
	}
	return copyID, tx.Commit()
}

func (h *Handler) DuplicateGroup(c *gin.Context) {
	var input DuplicateGroupInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_PAYLOAD", "path is required")
		return
	}
	group, err := h.service.DuplicateGroup(c.Request.Context(), c.Param("groupId"), input, c.GetString("user_id"))
	switch {
	case errors.Is(err, ErrGroupExists):
		response.Fail(c, http.StatusConflict, "GROUP_EXISTS", "A group with this path is already registered.")
		return
	case errors.Is(err, sql.ErrNoRows):
		response.Fail(c, http.StatusNotFound, "GROUP_NOT_FOUND", "The group to copy was not found.")
		return
	case err != nil:
		writeError(c, err, "DUPLICATE_GROUP_FAILED")
		return
	}
	response.OK(c, http.StatusCreated, group)
}
