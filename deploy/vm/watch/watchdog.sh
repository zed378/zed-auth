#!/usr/bin/env bash
#
# Reports what stopped happening (P0-20, BL-01).
#
# A backup too broken to start emits nothing, and a service whose secrets were
# deleted answers healthy until its next restart. So this asks for evidence of
# recent success and for the files a restart would need, rather than waiting for
# something to report a failure.
#
#   watchdog.sh             check, and notify if needed (the timer runs this)
#   watchdog.sh configure   store the Telegram bot token and chat (interactive)
#   watchdog.sh test        send a test message
#
# Exit status: 0 healthy, 1 problems found, 2 a notification could not be sent.

set -Euo pipefail
umask 077

readonly SECRETS_DIR="${AUTH_SECRETS_DIR:-/home/infra/auth-state/secrets}"
readonly ENV_FILE="${AUTH_ENV_FILE:-/home/infra/auth-state/.env}"
readonly STATE_DIR="${ZW_STATE_DIR:-/var/lib/zed-auth-watch}"
# Outside auth-state on purpose: the alert channel must survive the loss it reports.
readonly CONFIG="${ZW_TELEGRAM_CONFIG:-/etc/zed-auth-watch/telegram.env}"
readonly SERVICE="${ZW_SERVICE_CONTAINER:-zedauth-authservice-1}"
readonly POSTGRES="${ZW_POSTGRES_CONTAINER:-zedauth-postgres-1}"
readonly PROC_ROOT="${ZW_PROC_ROOT:-/proc}"
readonly API="${ZW_TELEGRAM_API:-https://api.telegram.org}"
readonly BACKUP_MAX_HOURS="${ZW_BACKUP_MAX_HOURS:-36}"
readonly OFFSITE_MAX_HOURS="${ZW_OFFSITE_MAX_HOURS:-168}"
readonly REPEAT_HOURS="${ZW_REPEAT_HOURS:-24}"

problems=()
problem() { problems+=("$1"); }

env_value() {
  sed -n "s/^$1=//p" "$2" 2>/dev/null | tail -1 | sed "s/^'\(.*\)'$/\1/; s/^\"\(.*\)\"$/\1/"
}

# --- Telegram ----------------------------------------------------------------

# The token travels to curl on stdin, never as an argument: arguments are
# visible to every user of the host through ps.
telegram() {
  local method=$1 token=$2
  shift 2
  printf 'url = "%s/bot%s/%s"\n' "$API" "$token" "$method" |
    curl --silent --show-error --max-time 20 --config - "$@"
}

send() {
  local token chat reply
  token=$(env_value TELEGRAM_BOT_TOKEN "$CONFIG")
  chat=$(env_value TELEGRAM_CHAT_ID "$CONFIG")
  if [[ -z "$token" || -z "$chat" ]]; then
    echo "no Telegram channel configured; run: sudo $0 configure" >&2
    return 1
  fi
  reply=$(telegram sendMessage "$token" --data-urlencode "chat_id=$chat" --data-urlencode "text=$1") || return 1
  if [[ "$reply" != *'"ok":true'* ]]; then
    echo "Telegram refused the message" >&2
    return 1
  fi
}

configure() {
  local token chat reply
  read -r -s -p "Bot token from @BotFather: " token
  echo
  [[ "$token" =~ ^[0-9]+:[A-Za-z0-9_-]{30,}$ ]] || { echo "that does not look like a bot token" >&2; return 1; }
  echo "Send any message to your bot in Telegram, then press Enter."
  read -r _
  reply=$(telegram getUpdates "$token") || return 1
  [[ "$reply" == *'"ok":true'* ]] || { echo "Telegram rejected the token" >&2; return 1; }
  echo "Chats that have written to the bot:"
  printf '%s' "$reply" | grep -o '"chat":{[^}]*}' | sort -u | sed 's/^"chat":/  /'
  read -r -p "Chat id to alert: " chat
  [[ "$chat" =~ ^-?[0-9]+$ ]] || { echo "a chat id is a number" >&2; return 1; }
  install -d -m 0700 "$(dirname "$CONFIG")" || return 1
  printf 'TELEGRAM_BOT_TOKEN=%s\nTELEGRAM_CHAT_ID=%s\n' "$token" "$chat" >"$CONFIG"
  chmod 600 "$CONFIG"
  send "Zed Auth watchdog configured on $(hostname)." && echo "test message sent"
}

# --- checks ------------------------------------------------------------------

check_age() {
  local file=$1 max=$2 what=$3 age
  if [[ ! -f "$file" ]]; then
    problem "$what: no success has been recorded"
    return
  fi
  age=$(( ($(date +%s) - $(stat -c %Y "$file")) / 3600 ))
  (( age < max )) || problem "$what: no success for more than $max hours"
}

check_state() {
  [[ -s "$ENV_FILE" ]] || problem "environment file is missing or empty: $ENV_FILE"
  if [[ ! -d "$SECRETS_DIR" || -z "$(find "$SECRETS_DIR" -maxdepth 1 -type f -print -quit 2>/dev/null)" ]]; then
    problem "secrets directory is missing or empty: $SECRETS_DIR. Do not restart the service"
  fi

  local refs key value ref
  if ! refs=$(docker exec "$POSTGRES" psql -U auth_owner -d auth -tAc \
      "select private_key_ref from signing_keys where status = 'current'" </dev/null 2>/dev/null) || [[ -z "$refs" ]]; then
    problem "cannot read the current signing keys from the database"
    refs=""
  fi
  while IFS= read -r key; do
    value=$(env_value "$key" "$ENV_FILE")
    [[ "$value" == file:* ]] && refs+=$'\n'"$value"
  done < <(sed -n 's/^\([A-Z0-9_]*_REF\)=.*/\1/p' "$ENV_FILE" 2>/dev/null)
  while IFS= read -r ref; do
    [[ -z "$ref" ]] && continue
    [[ -s "$SECRETS_DIR/${ref##*/}" ]] || problem "referenced secret is missing: ${ref##*/}"
  done <<<"$refs"

  # A bind mount follows an inode. A deleted and recreated directory leaves the
  # running service holding the old one, healthy until it restarts.
  local pid mounted
  pid=$(docker inspect "$SERVICE" --format '{{.State.Pid}}' </dev/null 2>/dev/null) || pid=""
  if [[ ! "$pid" =~ ^[1-9][0-9]*$ ]]; then
    problem "the service container is not running: $SERVICE"
  else
    mounted=$(stat -L -c '%d:%i' "$PROC_ROOT/$pid/root/etc/zed-auth/secrets" 2>/dev/null)
    if [[ -z "$mounted" || "$mounted" != "$(stat -L -c '%d:%i' "$SECRETS_DIR" 2>/dev/null)" ]]; then
      problem "the running service is not mounted on the current secrets directory. Do not restart it"
    fi

    local client_ip_header trusted_cidrs gateway
    client_ip_header=$(env_value AUTH_CLIENT_IP_HEADER "$ENV_FILE")
    if [[ -n "$client_ip_header" ]]; then
      trusted_cidrs=$(env_value AUTH_TRUSTED_PROXY_CIDRS "$ENV_FILE")
      if [[ -z "$trusted_cidrs" ]]; then
        problem "AUTH_TRUSTED_PROXY_CIDRS is empty while AUTH_CLIENT_IP_HEADER is set"
      elif [[ "${client_ip_header,,}" == "cf-connecting-ip" ]]; then
        # A host tunnel reaches the service from its network gateway. A proxy
        # container (Caddy, X-Forwarded-For) has its own address instead.
        gateway=$(docker inspect "$SERVICE" --format '{{range .NetworkSettings.Networks}}{{.Gateway}} {{end}}' \
          </dev/null 2>/dev/null) || gateway=""
        if ! python3 -c '
import ipaddress, sys
try:
    gateways = [ipaddress.ip_address(value) for value in sys.argv[1].split()]
    networks = [
        ipaddress.ip_network(value.strip(), strict=False)
        for value in sys.argv[2].split(",") if value.strip()
    ]
except ValueError:
    raise SystemExit(1)
raise SystemExit(0 if any(gateway in network for gateway in gateways for network in networks) else 1)
' "$gateway" "$trusted_cidrs"; then
          problem "AUTH_TRUSTED_PROXY_CIDRS does not include service network gateway"
        fi
      fi
    fi
  fi

  check_age "$STATE_DIR/db-backup.ok" "$BACKUP_MAX_HOURS" "database backup"
  check_age "$STATE_DIR/secrets-backup.ok" "$BACKUP_MAX_HOURS" "secrets backup"
  check_age "$STATE_DIR/offsite/ack" "$OFFSITE_MAX_HOURS" "off-host secrets copy"
}

run() {
  check_state

  local state="$STATE_DIR/alerted" digest="" previous="" age=0 host
  host=$(hostname)
  install -d -m 0755 "$STATE_DIR"
  if [[ -f "$state" ]]; then
    previous=$(<"$state")
    age=$(( ($(date +%s) - $(stat -c %Y "$state")) / 3600 ))
  fi

  if (( ${#problems[@]} == 0 )); then
    echo "healthy"
    if [[ -n "$previous" ]]; then
      send "Zed Auth on $host: recovered. All checks pass." || return 2
      rm -f "$state"
    fi
    return 0
  fi

  printf 'PROBLEM: %s\n' "${problems[@]}"
  digest=$(printf '%s\n' "${problems[@]}" | sha256sum | cut -d' ' -f1)
  if [[ "$digest" != "$previous" ]] || (( age >= REPEAT_HOURS )); then
    # State is written only after delivery, so a failed send is tried again.
    send "Zed Auth on $host needs attention:
$(printf -- '- %s\n' "${problems[@]}")" || return 2
    printf '%s' "$digest" >"$state"
  fi
  return 1
}

case "${1:-run}" in
  run) run ;;
  configure) configure ;;
  test) send "Zed Auth watchdog test from $(hostname)." && echo "test message sent" || exit 2 ;;
  *) echo "usage: $0 [run|configure|test]" >&2; exit 64 ;;
esac
