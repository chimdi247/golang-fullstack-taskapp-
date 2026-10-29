#!/usr/bin/env bash
# Usage: ./tests/scripts/run-k6.sh <smoke|load|stress|spike|soak|breakpoint|auth> [extra k6 args]
# Applies the test overlay (MailHog SMTP, lifted auth rate limits) and runs k6 inside the compose network.
# Without Docker: install k6 and run   k6 run -e BASE_URL=http://localhost tests/k6/smoke.js   against a running app.
set -euo pipefail
cd "$(dirname "$0")/../.."

TEST="${1:?usage: run-k6.sh <smoke|load|stress|spike|soak|breakpoint|auth> [k6 args]}"; shift || true
COMPOSE=(docker compose -f docker-compose.yml -f tests/docker-compose.tests.yml --profile mailhog)

"${COMPOSE[@]}" up -d --build backend frontend mailhog
echo "waiting for the API..."
until curl -fsS http://localhost/api/health >/dev/null 2>&1; do sleep 2; done

"${COMPOSE[@]}" run --rm k6 run --tag "testid=${TEST}-$(date +%Y%m%d-%H%M%S)" "$@" "/scripts/${TEST}.js"

echo
echo "Restore production settings with: docker compose up -d backend"
