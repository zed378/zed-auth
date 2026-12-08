#!/usr/bin/env bash
#
# Seeds two throwaway organizations, runs the webhook acceptance checks against
# the running deployment, and removes everything afterwards (P4-12).
#
# Runs ON the staging VM, like acceptance-delegation.sh, and seeds by SQL for
# the same reason: creating an organization needs INSTANCE_OWNER, which no
# fixture account should hold.
#
# The receiver is yours to provide, because the VM has no public address and
# the service must refuse any address that is not public:
#
#   HOOK_RECEIVER_URL  required. An https URL on port 443 that answers 2xx, whose
#                      host is in AUTH_WEBHOOK_ALLOWED_HOSTS.
#   HOOK_FAILING_URL   optional. An https URL on an allow-listed host that always
#                      answers non-2xx. Enables the bounded-retry check (~3 min).
#
# Everything created here is named with one prefix and deleted on exit, whether
# the run passed or not. The counts are printed rather than assumed.
set -Eeuo pipefail

STAMP="$(date +%s)"
PREFIX="hook-${STAMP}"
REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

[ -f "$HOME/auth-state/.env" ] || {
  echo "no $HOME/auth-state/.env — this runs on the staging VM, against its own stack" >&2
  exit 2
}
set -a; . "$HOME/auth-state/.env"; set +a

: "${HOOK_RECEIVER_URL:?set HOOK_RECEIVER_URL to a public https receiver that answers 2xx}"
[ -n "${AUTH_WEBHOOK_SEAL_KEY_REF:-}" ] || { echo "AUTH_WEBHOOK_SEAL_KEY_REF is not set: webhooks are off on this stack" >&2; exit 2; }
for target in "$HOOK_RECEIVER_URL" ${HOOK_FAILING_URL:+"$HOOK_FAILING_URL"}; do
  host=$(printf '%s' "$target" | sed -E 's#^https://([^/:]+).*#\1#')
  case ",${AUTH_WEBHOOK_ALLOWED_HOSTS:-}," in
    *",$host,"*) ;;
    *) echo "$host is not in AUTH_WEBHOOK_ALLOWED_HOSTS (${AUTH_WEBHOOK_ALLOWED_HOSTS:-empty})" >&2; exit 2 ;;
  esac
done

COMPOSE=(docker compose -f "$REPO/deploy/vm/docker-compose.tunnel.yml")
q() { "${COMPOSE[@]}" exec -T postgres psql -U auth_owner -d auth -tAqc "$1" 2>&1 | tr -d '\r'; }

ORGS="SELECT id FROM organizations WHERE name LIKE '${PREFIX}%'"
cleanup() {
  echo
  echo "Cleanup"
  # Children before parents: deliveries name events and endpoints.
  q "DELETE FROM webhook_deliveries WHERE org_id IN ($ORGS)" >/dev/null
  q "DELETE FROM webhook_endpoints  WHERE org_id IN ($ORGS)" >/dev/null
  q "DELETE FROM events             WHERE org_id IN ($ORGS)" >/dev/null
  q "DELETE FROM refresh_tokens     WHERE user_id IN (SELECT id FROM users WHERE email LIKE '${PREFIX}%')" >/dev/null
  q "DELETE FROM sessions           WHERE user_id IN (SELECT id FROM users WHERE email LIKE '${PREFIX}%')" >/dev/null
  q "DELETE FROM manager_roles      WHERE user_id IN (SELECT id FROM users WHERE email LIKE '${PREFIX}%')" >/dev/null
  q "DELETE FROM users              WHERE email LIKE '${PREFIX}%'" >/dev/null
  q "DELETE FROM applications       WHERE name LIKE '${PREFIX}%'" >/dev/null
  q "DELETE FROM projects           WHERE name LIKE '${PREFIX}%'" >/dev/null
  q "DELETE FROM organizations      WHERE name LIKE '${PREFIX}%'" >/dev/null
  echo "  organizations left: $(q "SELECT count(*) FROM organizations WHERE name LIKE '${PREFIX}%'")"
  echo "  users left:         $(q "SELECT count(*) FROM users WHERE email LIKE '${PREFIX}%'")"
  echo "  endpoints left:     $(q "SELECT count(*) FROM webhook_endpoints WHERE org_id IN ($ORGS)")"
}
trap cleanup EXIT

echo "Seeding ${PREFIX}"

INSTANCE=$(q "SELECT id FROM instances ORDER BY created_at LIMIT 1")
[ -n "$INSTANCE" ] || { echo "no instance row" >&2; exit 2; }

REDIRECT="http://localhost:9998/callback"
PASSWORD="Hook-$(head -c 18 /dev/urandom | base64 | tr -d '=+/')"
# cmd/passwordhash reads the password from the environment, not argv.
HASH=$(cd "$REPO/backend" && PASSWORD="$PASSWORD" go run ./cmd/passwordhash)
[ -n "$HASH" ] || { echo "passwordhash produced nothing" >&2; exit 2; }

org() { q "INSERT INTO organizations (instance_id, name) VALUES ('$INSTANCE', '$1') RETURNING id"; }
ORG=$(org "${PREFIX}-owner")
BYSTANDER=$(org "${PREFIX}-bystander")

admin() { # org, label -> user id, with ORG_ADMIN over that organization
  local id
  id=$(q "INSERT INTO users (org_id, email, password_hash, status, display_name)
          VALUES ('$1', '${PREFIX}-$2@example.test', '$HASH', 'active', '${PREFIX}-$2') RETURNING id")
  q "INSERT INTO manager_roles (user_id, role, scope_id) VALUES ('$id', 'ORG_ADMIN', '$1')" >/dev/null
  printf '%s' "$id"
}
admin "$ORG" owner-admin >/dev/null
admin "$BYSTANDER" bystander-admin >/dev/null

app() { # org, label -> client id of an SPA in a new project
  local project
  project=$(q "INSERT INTO projects (org_id, name) VALUES ('$1', '${PREFIX}-$2') RETURNING id")
  q "INSERT INTO applications (project_id, org_id, name, type, redirect_uris, grant_types)
     VALUES ('$project', '$1', '${PREFIX}-$2', 'spa', ARRAY['$REDIRECT'], ARRAY['authorization_code','refresh_token']) RETURNING id"
}
CLIENT=$(app "$ORG" owner-app)
BYSTANDER_CLIENT=$(app "$BYSTANDER" bystander-app)

echo "  owner     $ORG"
echo "  bystander $BYSTANDER"
echo

export ACCEPT_BASE="${ACCEPT_BASE:-http://127.0.0.1:10800}"
export ACCEPT_HOST="${ACCEPT_HOST:-auth.zedth.my.id}"
export HOOK_PREFIX="$PREFIX" HOOK_ORG="$ORG" HOOK_BYSTANDER_ORG="$BYSTANDER"
export HOOK_CLIENT="$CLIENT" HOOK_EMAIL="${PREFIX}-owner-admin@example.test"
export HOOK_BYSTANDER_CLIENT="$BYSTANDER_CLIENT" HOOK_BYSTANDER_EMAIL="${PREFIX}-bystander-admin@example.test"
export HOOK_PASSWORD="$PASSWORD" HOOK_RECEIVER_URL HOOK_FAILING_URL="${HOOK_FAILING_URL:-}"

cd "$REPO/scripts/acceptance/webhooks" && go run .
