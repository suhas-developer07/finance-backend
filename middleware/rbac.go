package middleware

import (
	"finance-backend/models"
	"finance-backend/utils"

	"github.com/labstack/echo/v4"
)

func RequireRoles(allowed ...models.Role) echo.MiddlewareFunc {
	allowedSet := make(map[models.Role]struct{}, len(allowed))
	for _, r := range allowed {
		allowedSet[r] = struct{}{}
	}

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			roleVal := c.Get("role")
			if roleVal == nil {
				return utils.Unauthorized(c, "authentication required")
			}

			role := models.Role(roleVal.(string))
			if _, ok := allowedSet[role]; !ok {
				return utils.Forbidden(c, "you do not have permission to perform this action")
			}

			return next(c)
		}
	}
}

func RequireActive(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		return next(c)
	}
}
