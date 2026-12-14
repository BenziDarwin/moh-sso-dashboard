package auth

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/moh-sso-dashboard/internal/authz"
	db "github.com/moh-sso-dashboard/internal/db/sqlc"
	"github.com/moh-sso-dashboard/internal/http/response"
	"github.com/moh-sso-dashboard/internal/middleware"
)

type failedSignInStore interface {
	RecentFailedSignIns(context.Context, db.RecentFailedSignInsParams) ([]db.RecentFailedSignInsRow, error)
}

type FailedSignIn struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	Username  string    `json:"username"`
	ClientID  string    `json:"clientId"`
	IP        string    `json:"ip"`
}

type FailedSignInsResponse struct {
	Count int64          `json:"count"`
	From  time.Time      `json:"from"`
	To    time.Time      `json:"to"`
	Items []FailedSignIn `json:"items"`
}

func (h *Handler) SetFailedSignInStore(store failedSignInStore) { h.failedSignIns = store }

// RegisterAdminRoutes keeps this auth-owned security signal available in both host profiles.
func RegisterAdminRoutes(admin *gin.RouterGroup, h *Handler) {
	if h == nil {
		return
	}
	admin.GET("/auth/failed-signins", middleware.RequireAdmin(), middleware.RequirePermission(authz.PermissionAuditRead), h.FailedSignIns)
}

func (h *Handler) FailedSignIns(c *gin.Context) {
	from, fromErr := time.Parse(time.RFC3339Nano, c.Query("from"))
	to, toErr := time.Parse(time.RFC3339Nano, c.Query("to"))
	if fromErr != nil || toErr != nil || !from.Before(to) || to.Sub(from) > 24*time.Hour {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", "from and to must specify a valid window of at most 24 hours")
		return
	}
	if h.failedSignIns == nil {
		response.Fail(c, http.StatusServiceUnavailable, "UNAVAILABLE", "Sign-in history is unavailable")
		return
	}
	rows, err := h.failedSignIns.RecentFailedSignIns(c.Request.Context(), db.RecentFailedSignInsParams{StartTime: from, EndTime: to})
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not load failed sign-ins")
		return
	}
	result := FailedSignInsResponse{From: from, To: to, Items: []FailedSignIn{}}
	for _, row := range rows {
		result.Count = row.Total
		result.Items = append(result.Items, FailedSignIn{ID: row.ID.String(), CreatedAt: row.CreatedAt.Time, Username: row.Username, ClientID: row.ClientID, IP: row.Ip})
	}
	response.OK(c, http.StatusOK, result)
}
