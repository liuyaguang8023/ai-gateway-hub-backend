package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ai-gateway-hub/backend/internal/model"
)

// RequireRole returns middleware that checks the user has at least one of the given roles.
func RequireRole(roles ...model.OrgRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := model.OrgRole(GetRole(c))
		userLevel := model.RoleLevel(userRole)

		requiredLevel := 0
		for _, r := range roles {
			if l := model.RoleLevel(r); l > requiredLevel {
				requiredLevel = l
			}
		}

		if userLevel < requiredLevel {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   "权限不足",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAdmin is a shorthand for RequireRole(admin).
var RequireAdmin = RequireRole(model.RoleAdmin)

// RequireManager is a shorthand for RequireRole(admin, manager).
var RequireManager = RequireRole(model.RoleAdmin, model.RoleManager)

// RequireDeveloper is a shorthand for RequireRole(admin, manager, developer).
var RequireDeveloper = RequireRole(model.RoleAdmin, model.RoleManager, model.RoleDeveloper)
