package middleware

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/made-printing-backend/pkg/contextutil"
	"github.com/bagusyanuar/made-printing-backend/pkg/response"
)

// PermissionChecker verifies whether a user holds a given permission code.
type PermissionChecker interface {
	HasPermission(ctx context.Context, userID, permission string) (bool, error)
}

// RequirePermission enforces explicit route-level RBAC permission checks.
func RequirePermission(checker PermissionChecker, permission string) fiber.Handler {
	required := strings.TrimSpace(permission)
	return func(c fiber.Ctx) error {
		if checker == nil {
			return response.Fail(c, fiber.StatusInternalServerError, "RBAC_NOT_CONFIGURED", "permission checker is not configured")
		}

		userID, err := contextutil.GetUserID(c)
		if err != nil || strings.TrimSpace(userID) == "" {
			return response.Fail(c, fiber.StatusUnauthorized, "AUTH_UNAUTHORIZED", "authentication required")
		}

		allowed, err := checker.HasPermission(c.Context(), userID, required)
		if err != nil {
			return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to verify permissions")
		}
		if !allowed {
			return response.Fail(c, fiber.StatusForbidden, "AUTH_FORBIDDEN", "you do not have permission to perform this action")
		}

		return c.Next()
	}
}
