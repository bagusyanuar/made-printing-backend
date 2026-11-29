package middleware

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/bagusyanuar/made-printing-backend/pkg/contextutil"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/response"
)

// Auth validates RS256 Bearer tokens and populates authenticated user claims into context locals.
func Auth(manager *jwt.Manager) fiber.Handler {
	return func(c fiber.Ctx) error {
		if manager == nil {
			return response.Fail(c, fiber.StatusUnauthorized, "AUTH_UNAUTHORIZED", "authentication is not configured")
		}

		header := c.Get(fiber.HeaderAuthorization)
		if header == "" {
			return response.Fail(c, fiber.StatusUnauthorized, "AUTH_UNAUTHORIZED", "authorization header is required")
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			return response.Fail(c, fiber.StatusUnauthorized, "AUTH_UNAUTHORIZED", "authorization header must be in Bearer <token> format")
		}

		claims, err := manager.ParseToken(strings.TrimSpace(parts[1]))
		if err != nil {
			if errors.Is(err, jwt.ErrTokenExpired) {
				return response.Fail(c, fiber.StatusUnauthorized, "AUTH_TOKEN_EXPIRED", "token has expired")
			}
			return response.Fail(c, fiber.StatusUnauthorized, "AUTH_INVALID_TOKEN", "invalid authentication token")
		}

		contextutil.SetUserID(c, claims.UserID)
		if claims.Role != "" {
			contextutil.SetUserRole(c, claims.Role)
		}
		if claims.RoleID != "" {
			contextutil.SetUserRoleID(c, claims.RoleID)
		}
		if claims.Email != "" {
			contextutil.SetUserEmail(c, claims.Email)
		}
		c.Locals("claims", claims)

		if span := trace.SpanFromContext(c.Context()); span.SpanContext().IsValid() {
			attrs := []attribute.KeyValue{
				attribute.String("enduser.id", claims.UserID),
			}
			if claims.Role != "" {
				attrs = append(attrs, attribute.String("enduser.role", claims.Role))
			}
			span.SetAttributes(attrs...)
		}

		return c.Next()
	}
}
