# Authentication & Security Rules

Guidelines for JWT authentication, refresh token cookies, and route protection.

## 1. Dual-Token Strategy

*   **Access Token**: Short-lived (e.g., 15m to 24h), delivered in response JSON payload. Transmitted via `Authorization: Bearer <access_token>`.
*   **Refresh Token**: Longer-lived (e.g., 7 days), delivered strictly via `HttpOnly`, `Secure` (in production), `SameSite=Lax` (or `Strict`) cookie. Never expose in response body.
*   **PowerSync Compatibility**: Access token claims (e.g., `sub` = `user_id`, `role`) may also be used by the POS client connector (`fetchCredentials`) for PowerSync authentication if configured with matching JWT verification.

## 2. Route Protection Middleware

*   Use `middleware.Auth(accessTokenManager)` to protect authenticated endpoints.
*   The middleware extracts `user_id` and `role` claims and stores them via `contextutil` / `c.Locals(...)`.
*   Handlers MUST retrieve authenticated user metadata via `pkg/contextutil` (e.g., `contextutil.GetUserID(c)`) instead of unsafe raw type assertions like `c.Locals("user_id").(string)`.
