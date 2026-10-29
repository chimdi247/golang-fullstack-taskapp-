# Tests

| Kind | Tool | Where | Run |
|---|---|---|---|
| Unit - backend (Go) | `go test` | `backend-golang/internal/**/*_test.go` (Go keeps tests next to the code) | `cd tests && npm run test:unit:go` (uses docker if Go is not installed) or `cd backend-golang && go test ./...` |
| Unit - frontend | Vitest + jsdom | `tests/unit/frontend` | `cd tests && npm install && npm run test:unit` |
| Integration - real HTTP against the stack (+ real SMTP via MailHog) | Vitest + fetch | `tests/integration` | `npm run test:integration` |
| End-to-end UI | **Cypress** | `tests/cypress` | `npm run test:e2e` (`test:e2e:open` for the GUI) |
| UI (second browser stack) | **Selenium WebDriver** | `tests/selenium` | `npm run test:selenium` |
| Smoke | k6 | `tests/k6/smoke.js` | `npm run perf:smoke` |
| Load | k6 | `tests/k6/load.js` | `npm run perf:load` |
| Stress | k6 | `tests/k6/stress.js` | `npm run perf:stress` |
| Spike | k6 | `tests/k6/spike.js` | `npm run perf:spike` |
| Soak (30 min, `-e SOAK_DURATION=4h`) | k6 | `tests/k6/soak.js` | `npm run perf:soak` |
| Breakpoint / capacity | k6 | `tests/k6/breakpoint.js` | `npm run perf:breakpoint` |
| Auth under load (bcrypt, forgot-password) | k6 | `tests/k6/auth.js` | `npm run perf:auth` |

## What the Go tests cover (`backend-golang/internal`)
* `auth` - password policy, bcrypt, reset tokens, JWT issue/verify, expiry, tampering, `alg: none`, wrong secret / issuer
* `handlers` - the full HTTP API against the real Fiber app (in-memory stores, fake mailer): registration + welcome e-mail,
  validation, duplicate e-mail, login (no user enumeration), JWT middleware (missing / garbage / expired / unknown user),
  **users only see and change their own tasks**, forgot / reset flow (single use, expiry, old sessions signed out, newer link replaces older),
  rate limiting, CORS, security headers
* `mailer` - MIME building, header-injection stripping, HTML escaping, delivery against a fake SMTP server, refusal to send credentials without STARTTLS
* `store` - memory store behaviour; with `MONGODB_TEST_URI` set, the same guarantees (unique e-mail index, owner scoping) against a real MongoDB
* `config` - validation (JWT secret length, no memory store in production), parsing

## Running the stack for integration / e2e / performance tests
The overlay adds **MailHog** (the backend sends real SMTP to it, so tests read the reset link from the e-mail like a user would)
and lifts the auth rate limits (otherwise load tests would only see 429s):

```bash
docker compose -f docker-compose.yml -f tests/docker-compose.tests.yml --profile mailhog up -d --build
cd tests && npm install
npm run test:integration && npm run test:e2e && npm run test:selenium
npm run perf:smoke            # k6 runs in docker inside the compose network
```
Restore normal settings with `docker compose up -d backend`.

Selenium Grid in docker: add `--profile selenium`, then
`SELENIUM_REMOTE_URL=http://localhost:4444/wd/hub APP_URL=http://frontend API_URL=http://frontend/api npm run test:selenium`.
k6 without Docker: `k6 run -e BASE_URL=http://localhost tests/k6/smoke.js`.
