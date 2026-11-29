package delivery

import (
	"errors"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	authdomain "github.com/bagusyanuar/made-printing-backend/internal/modules/auth/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/auth/usecase"
	userdomain "github.com/bagusyanuar/made-printing-backend/internal/modules/user/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/contextutil"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/response"
)

// CookieConfig controls environment-aware attributes for the refresh_token cookie.
type CookieConfig struct {
	Name        string
	Secure      bool
	SameSite    string
	Partitioned bool
	MaxAge      time.Duration
}

// AuthHandler handles HTTP transport for authentication and self-service session endpoints.
type AuthHandler struct {
	uc        usecase.AuthUsecase
	cookieCfg CookieConfig
	log       *slog.Logger
}

// RegisterAuthRoutes mounts public and protected auth routes to the Fiber router.
func RegisterAuthRoutes(
	router fiber.Router,
	uc usecase.AuthUsecase,
	jwtManager *jwt.Manager,
	cookieCfg CookieConfig,
	log *slog.Logger,
) *AuthHandler {
	if cookieCfg.Name == "" {
		cookieCfg.Name = "refresh_token"
	}
	if cookieCfg.SameSite == "" {
		cookieCfg.SameSite = "Lax"
	}
	if cookieCfg.MaxAge <= 0 {
		cookieCfg.MaxAge = 7 * 24 * time.Hour
	}
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}

	h := &AuthHandler{
		uc:        uc,
		cookieCfg: cookieCfg,
		log:       log,
	}

	authGroup := router.Group("/auth")
	authGroup.Post("/login", h.Login)
	authGroup.Post("/refresh", h.RefreshToken)
	authGroup.Post("/logout", h.Logout)

	protected := authGroup.Group("", middleware.Auth(jwtManager))
	protected.Get("/me", h.Me)
	protected.Put("/me/password", h.ChangePassword)

	return h
}

// Login godoc
// @Summary      Login
// @Description  Authenticate with identifier and password, issuing an RS256 access token and HttpOnly refresh_token cookie
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      LoginRequest  true  "Login Payload"
// @Success      200      {object}  response.SuccessResponse{data=usecase.AuthOutput}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Failure      429      {object}  response.ErrorResponse
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	res, err := h.uc.Login(c.Context(), usecase.LoginInput{
		Identifier: req.Identifier,
		Password:   req.Password,
	})
	if err != nil {
		return h.mapError(c, err)
	}

	h.setRefreshTokenCookie(c, res.Tokens.RefreshToken)
	return response.Success(c, fiber.StatusOK, "login successful", res)
}

// RefreshToken godoc
// @Summary      Refresh access token
// @Description  Rotate the HttpOnly refresh_token cookie and issue a new RS256 access token
// @Tags         auth
// @Produce      json
// @Success      200  {object}  response.SuccessResponse{data=authdomain.TokenPair}
// @Failure      401  {object}  response.ErrorResponse
// @Failure      403  {object}  response.ErrorResponse
// @Router       /auth/refresh [post]
func (h *AuthHandler) RefreshToken(c fiber.Ctx) error {
	refreshToken := c.Cookies(h.cookieCfg.Name)
	if refreshToken == "" {
		return response.Fail(c, fiber.StatusUnauthorized, "AUTH_REFRESH_TOKEN_REQUIRED", "refresh token is required")
	}

	tokens, err := h.uc.RefreshToken(c.Context(), refreshToken)
	if err != nil {
		return h.mapError(c, err)
	}

	h.setRefreshTokenCookie(c, tokens.RefreshToken)
	return response.Success(c, fiber.StatusOK, "token refreshed successfully", tokens)
}

// Logout godoc
// @Summary      Logout
// @Description  Clear the HttpOnly refresh_token cookie
// @Tags         auth
// @Produce      json
// @Success      200  {object}  response.SuccessResponse
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(c fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:        h.cookieCfg.Name,
		Value:       "",
		Expires:     time.Now().Add(-time.Hour),
		MaxAge:      -1,
		HTTPOnly:    true,
		Secure:      h.cookieCfg.Secure,
		SameSite:    h.cookieCfg.SameSite,
		Partitioned: h.cookieCfg.Partitioned,
		Path:        "/",
	})
	return response.Success(c, fiber.StatusOK, "logout successful", nil)
}

// Me godoc
// @Summary      Get current user profile
// @Description  Return the profile of the currently authenticated user
// @Tags         auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.SuccessResponse{data=usecase.UserProfileOutput}
// @Failure      401  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /auth/me [get]
func (h *AuthHandler) Me(c fiber.Ctx) error {
	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return response.Fail(c, fiber.StatusUnauthorized, "AUTH_UNAUTHORIZED", "authentication required")
	}

	profile, err := h.uc.Me(c.Context(), userID)
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "profile retrieved successfully", profile)
}

// ChangePassword godoc
// @Summary      Change own password
// @Description  Update the currently authenticated user's own password
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      ChangePasswordRequest  true  "Change Password Payload"
// @Success      200      {object}  response.SuccessResponse
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /auth/me/password [put]
func (h *AuthHandler) ChangePassword(c fiber.Ctx) error {
	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return response.Fail(c, fiber.StatusUnauthorized, "AUTH_UNAUTHORIZED", "authentication required")
	}

	var req ChangePasswordRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	if err := h.uc.ChangePassword(c.Context(), usecase.ChangePasswordInput{
		UserID:          userID,
		CurrentPassword: req.CurrentPassword,
		NewPassword:     req.NewPassword,
	}); err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "password updated successfully", nil)
}

func (h *AuthHandler) setRefreshTokenCookie(c fiber.Ctx, token string) {
	if token == "" {
		return
	}
	c.Cookie(&fiber.Cookie{
		Name:        h.cookieCfg.Name,
		Value:       token,
		Expires:     time.Now().Add(h.cookieCfg.MaxAge),
		MaxAge:      int(h.cookieCfg.MaxAge.Seconds()),
		HTTPOnly:    true,
		Secure:      h.cookieCfg.Secure,
		SameSite:    h.cookieCfg.SameSite,
		Partitioned: h.cookieCfg.Partitioned,
		Path:        "/",
	})
}

func (h *AuthHandler) mapError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, authdomain.ErrInvalidCredentials):
		return response.Fail(c, fiber.StatusUnauthorized, "AUTH_INVALID_CREDENTIALS", "invalid username or password")
	case errors.Is(err, authdomain.ErrAccountInactive):
		return response.Fail(c, fiber.StatusForbidden, "AUTH_ACCOUNT_INACTIVE", "user account is inactive or suspended")
	case errors.Is(err, authdomain.ErrTokenExpired):
		return response.Fail(c, fiber.StatusUnauthorized, "AUTH_TOKEN_EXPIRED", "token has expired")
	case errors.Is(err, authdomain.ErrInvalidToken):
		return response.Fail(c, fiber.StatusUnauthorized, "AUTH_INVALID_TOKEN", "invalid authentication token")
	case errors.Is(err, authdomain.ErrCurrentPasswordMismatch):
		return response.Fail(c, fiber.StatusBadRequest, "AUTH_INVALID_CURRENT_PASSWORD", "current password does not match")
	case errors.Is(err, authdomain.ErrSamePassword):
		return response.Fail(c, fiber.StatusUnprocessableEntity, "AUTH_SAME_PASSWORD", "new password cannot be the same as current password")
	case errors.Is(err, authdomain.ErrPasswordTooLong):
		return response.Fail(c, fiber.StatusBadRequest, "PASSWORD_TOO_LONG", "password exceeds maximum allowed length of 72 bytes")
	case errors.Is(err, authdomain.ErrTooManyAttempts):
		return response.Fail(c, fiber.StatusTooManyRequests, "AUTH_TOO_MANY_ATTEMPTS", "too many failed login attempts, please try again later")
	case errors.Is(err, userdomain.ErrUserNotFound):
		return response.Fail(c, fiber.StatusNotFound, "USER_NOT_FOUND", "user not found")
	default:
		h.log.ErrorContext(c.Context(), "unexpected error in auth handler", slog.Any("error", err))
		return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
	}
}
