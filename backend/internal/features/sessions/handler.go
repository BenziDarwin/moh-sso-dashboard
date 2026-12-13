package sessions

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/moh-sso-dashboard/internal/http/response"
	sharedservice "github.com/moh-sso-dashboard/internal/service"
	"github.com/moh-sso-dashboard/internal/utils"
)

type Handler struct {
	sessionService Service
	audit          *sharedservice.AuditService
}

func NewHandler(
	sessionService Service,
) *Handler {
	return &Handler{
		sessionService: sessionService,
	}
}

// WithAudit records administrators' sign-outs in the audit log.
func (h *Handler) WithAudit(audit *sharedservice.AuditService) *Handler {
	h.audit = audit
	return h
}

func (h *Handler) GetUserSessions(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	userID := userIDValue.(string)

	sessions, err := h.sessionService.GetUserSessions(userID)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "request failed")
		return
	}

	response.OK(c, http.StatusOK, toSessionResponses(sessions))
}

// LogoutSession ends one of the signed-in user's own sessions.
func (h *Handler) LogoutSession(c *gin.Context) {
	sessionID := c.Param("id")
	if sessionID == "" {
		response.Fail(c, http.StatusBadRequest, "BAD_REQUEST", "session id is required")
		return
	}
	h.logoutSession(c, c.GetString("user_id"), sessionID)
}

// AdminGetUserSessions lists another user's sessions.
func (h *Handler) AdminGetUserSessions(c *gin.Context) {
	userID, ok := adminTargetUser(c)
	if !ok {
		return
	}
	sessions, err := h.sessionService.GetUserSessions(userID)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "request failed")
		return
	}
	response.OK(c, http.StatusOK, toSessionResponses(sessions))
}

// AdminLogoutUserSession ends one session of another user.
func (h *Handler) AdminLogoutUserSession(c *gin.Context) {
	userID, ok := adminTargetUser(c)
	if !ok {
		return
	}
	if h.logoutSession(c, userID, c.Param("sessionId")) {
		h.record(c, "user.session_ended", map[string]any{"user_id": userID, "session_id": c.Param("sessionId")})
	}
}

// AdminLogoutUser ends every session of another user.
func (h *Handler) AdminLogoutUser(c *gin.Context) {
	userID, ok := adminTargetUser(c)
	if !ok {
		return
	}
	if err := h.sessionService.LogoutUser(userID); err != nil {
		response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "request failed")
		return
	}
	h.record(c, "user.signed_out_everywhere", map[string]any{"user_id": userID})
	c.Status(http.StatusNoContent)
}

func (h *Handler) logoutSession(c *gin.Context, userID, sessionID string) bool {
	err := h.sessionService.LogoutUserSession(userID, sessionID)
	switch {
	case errors.Is(err, ErrSessionNotFound):
		response.Fail(c, http.StatusNotFound, "SESSION_NOT_FOUND", "session not found")
		return false
	case err != nil:
		response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "request failed")
		return false
	}
	c.Status(http.StatusNoContent)
	return true
}

func adminTargetUser(c *gin.Context) (string, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil || id == uuid.Nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_UUID", "Invalid user ID")
		return "", false
	}
	return id.String(), true
}

func (h *Handler) record(c *gin.Context, action string, meta map[string]any) {
	if h.audit == nil {
		return
	}
	meta["ip"] = c.ClientIP()
	meta["user_agent"] = c.Request.UserAgent()
	_ = h.audit.Log(c.Request.Context(), utils.ToNullUUID(c.GetString("user_id")), action, meta)
}
