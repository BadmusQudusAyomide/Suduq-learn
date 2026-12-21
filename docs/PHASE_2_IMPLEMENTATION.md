# Phase 2 — Authentication and Personal Course Workspaces

## Delivered

- Secure Go registration and login API under `/api/v1/auth`.
- Passwords are salted and hashed with Node's built-in scrypt implementation; plaintext passwords are never persisted.
- Opaque random session tokens are stored only as SHA-256 hashes and delivered through `HttpOnly`, `SameSite=Lax` cookies with a 14-day expiry.
- Logout revokes the current session. Password recovery creates a single-use, expiring reset token and revokes existing sessions after reset.
- `/api/v1/me` provides the authenticated profile and supports profile updates.
- React authentication screen supports sign in, registration, and password recovery. The app shell is now protected by the authenticated session check.
- Course CRUD routes are owner-scoped: list, create, read, edit, soft-delete, archive, and restore.
- Course fields include code, title, description, credit units, lecturer, examination date, topics, and lecture weeks.
- Course codes are normalized per owner but are not globally unique, so different students can independently create `CSC 301`.
- PostgreSQL migration creates the user/session/course structure, personal notes, progress tables, indexes, and row-level security policies.
- Repository queries include `owner_user_id`/`user_id` filters even with RLS enabled as defense in depth.
- Automated tests cover owner access, cross-student denial, missing-resource denial, duplicate course codes across owners, multiple courses, password hashing, session token hashing, and cookie behavior.

## API surface

```text
POST   /api/v1/auth/register
POST   /api/v1/auth/login
POST   /api/v1/auth/logout
POST   /api/v1/auth/password-recovery
POST   /api/v1/auth/password-reset
GET    /api/v1/me
PATCH  /api/v1/me
GET    /api/v1/courses
POST   /api/v1/courses
GET    /api/v1/courses/{courseId}
PATCH  /api/v1/courses/{courseId}
DELETE /api/v1/courses/{courseId}
POST   /api/v1/courses/{courseId}/archive
POST   /api/v1/courses/{courseId}/restore
GET    /api/v1/courses/{courseId}/structure
PUT    /api/v1/courses/{courseId}/topics/replace
PUT    /api/v1/courses/{courseId}/lecture-weeks/replace
```

## Local setup

1. Create a Neon PostgreSQL project and copy its pooled connection string.
2. Apply `server/migrations/001_phase2_auth_courses.sql` using Neon SQL Editor or a migration runner.
3. Set `DATABASE_URL` and optionally `PORT`, `WEB_ORIGIN`, and `NODE_ENV`.
4. Start the Go API with `npm run server:start` or run `go run ./cmd/api` from the `server` directory.
5. Start the frontend with `npm run dev`.

The canonical backend is now Go 1.27 with `pgx/v5` and Neon PostgreSQL. The earlier `server/src` TypeScript implementation is retained only as a migration reference and is not the project runtime.

## Verification

```text
go test ./server/... → Go tests passed
npm run build        → production frontend build passed
```
