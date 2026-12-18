# RentSync server

The API is a Go HTTP service backed by MySQL. Authentication routes are versioned
under `/api/v1`; database migrations are applied at startup.

## Layout

```text
cmd/api/                       HTTP server entry point and dependency wiring
internal/config/               Environment configuration
internal/domain/               User, session, and property types
internal/http/handler/         Versioned API routes, cookies, CSRF, and JSON
internal/repository/            MySQL persistence and migrations
internal/repository/migrations/ SQL schema migrations
internal/service/               Authentication and SMTP email workflows
```

Public registration accepts only `OWNER` and `TENANT`. Users remain pending
until email verification. Tenant invitation codes are stored as hashes and
create a property relationship only when the tenant verifies their email.
Owners can create a property and issue a single-use invitation through the API:

```text
POST /api/v1/properties
POST /api/v1/properties/{propertyID}/invitations
```

## Configuration

Set these environment variables before starting the API:

| Variable | Required | Description |
| --- | --- | --- |
| `MYSQL_DSN` | yes | MySQL DSN, e.g. `user:password@tcp(db.example.net:3306)/rent_sync?charset=utf8mb4&parseTime=true&loc=UTC&tls=true`; certificate-validated TLS is required outside development |
| `FRONTEND_ORIGIN` | yes | Exact browser origin allowed for CORS/CSRF checks, e.g. `http://localhost:5173` |
| `APP_URL` | yes | Frontend base URL used in verification and reset links |
| `SMTP_HOST` | yes | SMTP server hostname (STARTTLS is required) |
| `SMTP_PORT` | no | SMTP port; defaults to `587` |
| `SMTP_FROM` | yes | Sender address, optionally with a display name |
| `SMTP_USERNAME` | no | SMTP account; configure together with `SMTP_PASSWORD` |
| `SMTP_PASSWORD` | no | SMTP account password |
| `ADDR` | no | API listen address; defaults to `:8080` |
| `APP_ENV` | no | Defaults to `production` |
| `COOKIE_SECURE` | no | Defaults to `true`; set to `false` only with `APP_ENV=development` for local HTTP |
| `DEBUG_MODE` | no | Defaults to `false`; set to `true` only with `APP_ENV=development` to disable authentication rate limits while developing |

For local development, the API loads `server/.env` when started from the
repository root, or `.env` when started from `server/`. Existing process
environment variables take precedence. `server/.env.example` is a reference
file; do not commit your `.env` or its secrets. In production, inject
configuration through the process environment or a secrets manager. The session
cookie is Secure, HttpOnly, SameSite=Strict, persistent for 30 days, and backed
by revocable database sessions. POST requests require a CSRF cookie/header pair;
session requests are also bound to a session-specific CSRF hash.
In production, serve the frontend and API on the same site (for example
`app.example.com` and `api.example.com`) so Strict cookies work across the
configured origins.

For local development, run MySQL and the API on port `8080`, then run Vite from
`client/`. Vite proxies `/api` to `http://127.0.0.1:8080`; override the target
with `VITE_API_PROXY_TARGET` if needed. Set `COOKIE_SECURE=false` only for local
HTTP development. The SMTP server must support STARTTLS for real email delivery.

## Routes

```text
GET  /api/v1/auth/csrf
POST /api/v1/auth/register
POST /api/v1/auth/login
POST /api/v1/auth/logout
GET  /api/v1/auth/me
POST /api/v1/auth/verify-email
POST /api/v1/auth/resend-verification
POST /api/v1/auth/forgot-password
POST /api/v1/auth/reset-password
POST /api/v1/properties
POST /api/v1/properties/{propertyID}/invitations
```

From `server/`, run:

```sh
go test ./...
go vet ./...
go run ./cmd/api
```

The MySQL persistence integration test is skipped unless `MYSQL_TEST_DSN` points
to a dedicated, isolated test database. Set it before running `go test ./...` to
exercise migrations, user activation, tenant-property association, session
revocation, password reset persistence, and database rate limits.
