package sessions

import (
	"github.com/gin-gonic/gin"

	"github.com/moh-sso-dashboard/internal/authz"
	"github.com/moh-sso-dashboard/internal/middleware"
)

func RegisterProtectedRoutes(protected *gin.RouterGroup, handler *Handler) {
	sessions := protected.Group("/sessions")
	{
		sessions.GET("", middleware.RequirePermission(authz.PermissionPortalAccess), handler.GetUserSessions)
		sessions.DELETE("/:id", middleware.RequirePermission(authz.PermissionPortalAccess), handler.LogoutSession)
	}
	// An administrator's view of another user's sessions.
	users := protected.Group("/admin/users")
	{
		users.GET("/:id/sessions", middleware.RequirePermission(authz.PermissionUsersRead), handler.AdminGetUserSessions)
		users.DELETE("/:id/sessions/:sessionId", middleware.RequirePermission(authz.PermissionUsersWrite), handler.AdminLogoutUserSession)
		users.POST("/:id/logout", middleware.RequirePermission(authz.PermissionUsersWrite), handler.AdminLogoutUser)
	}
}
