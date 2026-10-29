# Daily Tasks - Go + React + MongoDB, now with JWT authentication

A task list where **every user has their own private tasks**.

* **Backend** - Go, Fiber, MongoDB (`backend-golang/`, layered: `config`, `models`, `auth`, `mailer`, `store`, `handlers`)
* **Frontend** - React 18, Vite, TypeScript, Chakra UI, React Query, React Router (`client-reactjs/`)
* **Auth** - registration, login, forgot / reset password, JWT bearer tokens, Gmail SMTP e-mails

## Run it

```bash
cp .env.example .env     # set MONGO_ROOT_PASSWORD, JWT_SECRET (openssl rand -hex 32), SMTP_USER / SMTP_PASS (Gmail)
docker compose up -d --build
```
App: <http://localhost> (nginx serves the React build and proxies `/api` to the Go API).

### Gmail SMTP
Gmail rejects the normal password; use an **App Password** (needs 2-Step Verification):
<https://myaccount.google.com/apppasswords> -> `SMTP_USER=<you>@gmail.com`, `SMTP_PASS=<16 characters>`.
Port 587 (STARTTLS, default) and 465 (implicit TLS) are supported; credentials are never sent over an unencrypted connection.
Without credentials the app still works; e-mails fail to send and the error is logged.
To try the flows locally without Gmail: `docker compose --profile mailhog up -d` with `SMTP_HOST=mailhog SMTP_PORT=1025 SMTP_USER= SMTP_PASS=`
and open <http://localhost:8025>.

### Without Docker
```bash
cd backend-golang && cp .env.sample .env      # fill in MONGODB_URI, JWT_SECRET, SMTP_*
go run .                                       # API on :5000   (STORE=memory runs without MongoDB, data is lost on restart)
cd client-reactjs && npm install && npm run dev   # Vite on :5173, proxies /api to :5000
```

## API

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/api/auth/register` | - | `{name,email,password}` -> `201 {token, expiresAt, user}`; sends the welcome e-mail |
| POST | `/api/auth/login` | - | `{email,password}` -> `200 {token, expiresAt, user}` |
| POST | `/api/auth/forgot-password` | - | `{email}` -> always `200` (no account enumeration); e-mails a single-use link |
| POST | `/api/auth/reset-password` | - | `{token,password}`; the link is valid 30 min, single use, signs out all sessions |
| GET | `/api/auth/me` | Bearer | current user |
| GET / POST | `/api/todos` | Bearer | list **my** tasks / create a task |
| PATCH / DELETE | `/api/todos/:id` | Bearer | complete / delete **my** task (someone else's task -> `404`) |
| GET | `/api/health` | - | liveness + database ping |

Errors are `{"error": "message"}`.

## How authentication works
* **Passwords** - bcrypt (cost 12); policy: 8-72 characters with a letter and a digit (72 bytes is bcrypt's limit).
* **JWT** - HS256, 12 h (`JWT_TTL`), claims `sub`, `email`, `iss`, `iat`, `exp`, `tv`. Only HS256 is accepted (no `alg: none`).
  Implemented with the Go standard library (no new dependency); swap in `golang-jwt/jwt` by re-implementing `internal/auth/jwt.go`.
* **Revocation** - every request re-loads the user and compares the token's `tv` (token version). A password reset bumps it, so
  all previously issued tokens stop working immediately.
* **Private tasks** - each task stores its owner (`userId`); every query (`list`, `update`, `delete`) filters by the owner taken from the
  verified token - never from the request body. Another user's task behaves exactly like a missing one (`404`).
* **Forgot password** - random 256-bit token, only its SHA-256 is stored, 30 min expiry, single use, a newer request replaces the older
  link. The response is identical for unknown addresses; e-mail is sent in the background so timing does not leak either.
* **Hardening** - per-IP rate limits on the auth endpoints (429), unknown-user logins still run bcrypt (timing), 64 KB body limit,
  CORS limited to `FRONTEND_ORIGIN`, `Cache-Control: no-store` on auth responses, e-mail header injection stripped, user data HTML-escaped in e-mails.
* **Frontend** - the JWT is kept in `localStorage` (simple for a SPA, but readable by any script on the page). A 401 anywhere signs the user out and
  clears the React Query cache so one account's tasks are never shown to the next.

## Existing data
Tasks created before this change have no `userId` and are therefore invisible to everyone. Assign them to an account, e.g. in `mongosh`:
`db.todos.updateMany({userId: {$exists: false}}, {$set: {userId: ObjectId("<user id>"), created_at: new Date()}})`

## Tests
`tests/README.md`: Go unit tests (`go test ./...`), frontend unit, integration, Cypress, Selenium, and k6 smoke / load / stress / spike / soak / breakpoint / auth.
