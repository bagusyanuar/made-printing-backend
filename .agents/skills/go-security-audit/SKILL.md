---
name: go-security-audit
description: >-
  Audit and harden Go backend applications against security vulnerabilities.
  Use when reviewing endpoints for OWASP Top 10, SQL injection risks, sensitive data exposure in logs,
  JWT authentication hardening, and CORS/security headers.
---

# Go Security Audit & API Hardening Playbook

Security guidelines and checklist based on OWASP API Security Top 10 for `made-printing-backend`.

---

## 1. Injection Prevention (SQLi & Command Injection)
* **Parameterized Queries Only:** Always use `?` placeholders in GORM (`Where("email = ?", req.Email)`). Never concatenate strings or `fmt.Sprintf` in SQL.
* **Dynamic `ORDER BY` Whitelisting:** Validate user-supplied sort fields against an explicit `map[string]string` whitelist before passing to `.Order(...)`.

## 2. Sensitive Data & Log Sanitization
* **OpenTelemetry / `slog` Redaction:** Never log raw passwords, PINs, JWT tokens, or OTLP Basic Auth credentials. Mask phone numbers/emails if needed.
* **DTO Separation:** Never serialize domain entities containing `Password` or `Pin` hashes directly in HTTP responses — always map to explicit Response DTOs.

## 3. Authentication & JWT Security
* **Constant-Time Comparison:** Use `crypto/subtle.ConstantTimeCompare` when comparing API keys, webhook signatures, or secret tokens.
* **Algorithm Verification:** Explicitly verify signing method (`RS256` / `HMAC`) and reject `alg: "none"`.
* **Refresh Token Cookie Attributes:** Set `HTTPOnly: true`, `Secure: cfg.AppEnv == "production"`, `SameSite: "Lax"` (or `"Strict"`).

## 4. Middleware & Network Defense
* **Rate Limiting:** Protect `/api/v1/auth/login` and `/api/v1/auth/refresh` with rate limiting.
* **Restrictive CORS:** Never use `AllowOrigins: "*"` alongside `AllowCredentials: true` in production.
* **Sync Endpoint Auth:** `POST /api/v1/sync/upload` MUST verify authenticated user JWT and validate ownership/permissions for every mutation in the batch.

## 5. Security Audit Checklist
- [ ] All DB query parameters bound with `?`?
- [ ] Dynamic `ORDER BY` validated against whitelist?
- [ ] Passwords/PINs hashed with Argon2id?
- [ ] Secrets/tokens/PII excluded from `slog` & OTel span attributes?
- [ ] Response DTOs exclude `password`/`pin` hashes?
- [ ] Auth endpoints rate-limited and CORS origins restricted?
