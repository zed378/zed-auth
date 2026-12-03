#!/usr/bin/env bash
#
# Tests deploy/vm/watch/ against a temporary tree, with stand-ins for docker and
# curl (P0-20). Linux only; needs bash, openssl and GNU coreutils.
#
# Every alert condition is paired with the healthy tree raising nothing, so a
# watchdog that always complains, or never does, fails here.

set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
WATCH="$ROOT/deploy/vm/watch"
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT

passed=0
failed=0
ok() { passed=$((passed + 1)); printf '  ok    %s\n' "$1"; }
bad() { failed=$((failed + 1)); printf '  FAIL  %s\n' "$1"; [[ -n "${2:-}" ]] && printf '        %s\n' "$2"; }
check() { local what=$1; shift; if "$@" >/dev/null 2>&1; then ok "$what"; else bad "$what"; fi; }
refute() { local what=$1; shift; if "$@" >/dev/null 2>&1; then bad "$what"; else ok "$what"; fi; }
has() { grep -qF -- "$2" <<<"$1"; }

TOKEN="123456789:TEST-token-abcdefghijklmnopqrstuvwxyz012345"

# --- the fake host -----------------------------------------------------------

mkdir -p "$T/bin" "$T/state-dir/secrets" "$T/proc/4242/root/etc/zed-auth" "$T/watch/offsite" "$T/etc"
printf 'private-key-material' >"$T/state-dir/secrets/jwt-signing-abc.pem"
printf 'saml-key-material' >"$T/state-dir/secrets/saml-signing-def.pem"
printf 'seal' >"$T/state-dir/secrets/mfa-seal-key"
cat >"$T/state-dir/.env" <<EOF
AUTH_ENV='staging'
AUTH_MFA_SEAL_KEY_REF='file:/etc/zed-auth/secrets/mfa-seal-key'
AUTH_POSTGRES_OWNER_PASSWORD='\$(touch $T/evaluated)'
AUTH_CLIENT_IP_HEADER=
AUTH_TRUSTED_PROXY_CIDRS=
EOF
ln -s "$T/state-dir/secrets" "$T/proc/4242/root/etc/zed-auth/secrets"
printf 'TELEGRAM_BOT_TOKEN=%s\nTELEGRAM_CHAT_ID=42\n' "$TOKEN" >"$T/etc/telegram.env"

cat >"$T/bin/docker" <<EOF
#!/usr/bin/env bash
case "\$1" in
  exec) [[ -f "$T/db-down" ]] && exit 1
        printf '%s\n' file:/etc/zed-auth/secrets/jwt-signing-abc.pem file:/etc/zed-auth/secrets/saml-signing-def.pem ;;
  inspect)
    [[ -f "$T/service-down" ]] && exit 1
    case "\$*" in
      *NetworkSettings.Networks*) cat "$T/gateway" ;;
      *) echo 4242 ;;
    esac ;;
esac
EOF
cat >"$T/bin/curl" <<EOF
#!/usr/bin/env bash
printf '%s\n' "\$*" >>"$T/curl.args"
cat >>"$T/curl.stdin"
[[ -f "$T/telegram-down" ]] && exit 7
printf '{"ok":true}'
EOF
printf '172.27.0.1\n' >"$T/gateway"
chmod +x "$T/bin/docker" "$T/bin/curl"

export PATH="$T/bin:$PATH"
export AUTH_SECRETS_DIR="$T/state-dir/secrets" AUTH_ENV_FILE="$T/state-dir/.env"
export ZW_STATE_DIR="$T/watch" ZW_ACK_DIR="$T/watch/offsite" ZW_TELEGRAM_CONFIG="$T/etc/telegram.env"
export ZW_PROC_ROOT="$T/proc" ZW_LOCAL_DIR="$T/local" ZW_OFFSITE_DIR="$T/offsite"
export ZW_OFFSITE_GROUP; ZW_OFFSITE_GROUP=$(id -gn)
export ZW_RECIPIENT="$T/etc/recipient.pem"

openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=test \
  -keyout "$T/private.pem" -out "$T/etc/recipient.pem" 2>/dev/null

backup() { bash "$WATCH/backup-secrets.sh" 2>&1; }
gate() { SSH_ORIGINAL_COMMAND="$1" bash "$WATCH/pull-gate.sh"; }
watchdog() { : >"$T/curl.args"; out=$(bash "$WATCH/watchdog.sh" 2>&1); rc=$?; }
sent() { grep -c sendMessage "$T/curl.stdin" 2>/dev/null || true; }

# --- secrets backup ----------------------------------------------------------

echo "secrets backup"
out=$(backup); rc=$?
[[ $rc -eq 0 ]] && ok "succeeds on a complete tree" || bad "succeeds on a complete tree" "$out"
plain=$(ls "$T/local"/*.tar); cipher=$(ls "$T/offsite"/*.cms)
[[ $(stat -c %a "$plain") == 600 ]] && ok "the local copy is mode 0600" || bad "the local copy is mode 0600"
[[ $(stat -c %a "$cipher") == 640 ]] && ok "the off-host copy is mode 0640" || bad "the off-host copy is mode 0640"
refute "the off-host copy does not contain the key in clear" grep -a -q private-key-material "$cipher"
check "the off-host copy decrypts with the private key" \
  openssl cms -decrypt -binary -inform DER -in "$cipher" -inkey "$T/private.pem" -out "$T/decrypted.tar"
check "and equals the local copy" cmp "$plain" "$T/decrypted.tar"
mkdir "$T/restore" && tar -xf "$T/decrypted.tar" -C "$T/restore"
check "a restore reproduces the secrets" diff -r "$T/state-dir/secrets" "$T/restore/secrets"
check "a restore reproduces the environment file" cmp "$T/state-dir/.env" "$T/restore/env"
openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=other -keyout "$T/other.pem" -out "$T/other.crt" 2>/dev/null
refute "another private key cannot decrypt it" \
  openssl cms -decrypt -binary -inform DER -in "$cipher" -inkey "$T/other.pem" -out /dev/null
refute "the environment file is not evaluated" test -e "$T/evaluated"

for missing in jwt-signing-abc.pem mfa-seal-key; do
  mv "$T/state-dir/secrets/$missing" "$T/hold"
  rm -f "$T/watch/secrets-backup.ok"
  out=$(backup); rc=$?
  [[ $rc -ne 0 ]] && has "$out" "$missing" && ok "fails when $missing is absent" || bad "fails when $missing is absent" "$out"
  refute "and records no success" test -e "$T/watch/secrets-backup.ok"
  mv "$T/hold" "$T/state-dir/secrets/$missing"
done
touch "$T/db-down"; out=$(backup); rc=$?; rm "$T/db-down"
[[ $rc -ne 0 ]] && ok "fails when the database cannot say which keys are current" || bad "fails without the database" "$out"
mv "$T/etc/recipient.pem" "$T/hold"; rm -rf "$T/offsite"; out=$(backup); rc=$?; mv "$T/hold" "$T/etc/recipient.pem"
[[ $rc -eq 0 && ! -e "$T/offsite" ]] && has "$out" "no off-host copy" && ok "without a certificate, says no off-host copy was made" || bad "no certificate" "$out"
sleep 1; backup >/dev/null

# --- pull gate ---------------------------------------------------------------

echo "pull gate"
latest=$(gate latest); name=${latest%% *}; sum=${latest##* }
[[ "$name" == *.tar.cms && ${#sum} -eq 64 ]] && ok "latest names the newest archive and its hash" || bad "latest" "$latest"
check "get returns exactly those bytes" bash -c '[[ "$(SSH_ORIGINAL_COMMAND="get '"$name"'" bash '"$WATCH"'/pull-gate.sh | sha256sum | cut -d" " -f1)" == "'"$sum"'" ]]'
for request in "" "sh" "get /etc/passwd" "get ../local/x.tar" "get $name; id" "latest; id" "get \$(id)" \
  "ack $name $(printf '0%.0s' {1..64})" "get ${name%.cms}"; do
  refute "refuses: ${request:-<empty>}" gate "$request"
done
refute "a refused acknowledgement leaves no record" test -e "$T/watch/offsite/ack"
check "accepts a correct acknowledgement" gate "ack $name $sum"
check "and records it" test -s "$T/watch/offsite/ack"
old="$T/offsite/staging-20000101T000000Z.tar.cms"; printf old >"$old"
refute "refuses to acknowledge an older archive" gate "ack ${old##*/} $(sha256sum "$old" | cut -d' ' -f1)"

# --- watchdog ----------------------------------------------------------------

echo "watchdog"
healthy() {
  touch "$T/watch/db-backup.ok" "$T/watch/secrets-backup.ok" "$T/watch/offsite/ack"
  rm -f "$T/watch/alerted"; : >"$T/curl.stdin"
}
healthy; watchdog
[[ $rc -eq 0 && $(sent) -eq 0 ]] && ok "a healthy tree raises nothing" || bad "healthy tree" "$out"

expect() { # description, expected text, break command, repair command
  healthy; eval "$3"; watchdog
  if [[ $rc -eq 1 && $(sent) -eq 1 ]] && has "$out" "$2"; then ok "$1"; else bad "$1" "rc=$rc $out"; fi
  eval "$4"
}
expect "missing environment file" "environment file is missing" 'mv "$T/state-dir/.env" "$T/hold"' 'mv "$T/hold" "$T/state-dir/.env"'
expect "empty secrets directory" "secrets directory is missing or empty" \
  'mv "$T/state-dir/secrets" "$T/hold"; mkdir "$T/state-dir/secrets"' 'rmdir "$T/state-dir/secrets"; mv "$T/hold" "$T/state-dir/secrets"'
expect "missing current signing key" "referenced secret is missing: jwt-signing-abc.pem" \
  'mv "$T/state-dir/secrets/jwt-signing-abc.pem" "$T/hold"' 'mv "$T/hold" "$T/state-dir/secrets/jwt-signing-abc.pem"'
expect "missing referenced seal key" "referenced secret is missing: mfa-seal-key" \
  'mv "$T/state-dir/secrets/mfa-seal-key" "$T/hold"' 'mv "$T/hold" "$T/state-dir/secrets/mfa-seal-key"'
mkdir -p "$T/deleted-dir"
expect "service mounted on a removed directory" "not mounted on the current secrets directory" \
  'ln -sfn "$T/deleted-dir" "$T/proc/4242/root/etc/zed-auth/secrets"' 'ln -sfn "$T/state-dir/secrets" "$T/proc/4242/root/etc/zed-auth/secrets"'
expect "service not running" "service container is not running" 'touch "$T/service-down"' 'rm "$T/service-down"'
expect "empty trusted proxy CIDRs with client-IP header" "AUTH_TRUSTED_PROXY_CIDRS is empty" \
  'printf "AUTH_CLIENT_IP_HEADER=X-Forwarded-For\nAUTH_TRUSTED_PROXY_CIDRS=\n" >>"$T/state-dir/.env"' \
  'printf "AUTH_CLIENT_IP_HEADER=\nAUTH_TRUSTED_PROXY_CIDRS=\n" >>"$T/state-dir/.env"'
# This must alert: removing the gateway trust check would leave this tree healthy.
expect "wrong trusted proxy CIDR does not include the service gateway" "does not include service network gateway" \
  'printf "AUTH_CLIENT_IP_HEADER=CF-Connecting-IP\nAUTH_TRUSTED_PROXY_CIDRS=10.0.0.0/8\n" >>"$T/state-dir/.env"' \
  'printf "AUTH_CLIENT_IP_HEADER=\nAUTH_TRUSTED_PROXY_CIDRS=\n" >>"$T/state-dir/.env"'
healthy; printf 'AUTH_CLIENT_IP_HEADER=CF-Connecting-IP\nAUTH_TRUSTED_PROXY_CIDRS=172.27.0.1/32\n' >>"$T/state-dir/.env"; watchdog
[[ $rc -eq 0 && $(sent) -eq 0 ]] && ok "trusted CIDR contains the service gateway" || bad "trusted gateway" "rc=$rc $out"
healthy; printf 'AUTH_CLIENT_IP_HEADER=X-Forwarded-For\nAUTH_TRUSTED_PROXY_CIDRS=172.27.0.9/32\n' >>"$T/state-dir/.env"; watchdog
[[ $rc -eq 0 && $(sent) -eq 0 ]] && ok "a proxy container address is not compared with the gateway" || bad "proxy container" "rc=$rc $out"
printf 'AUTH_CLIENT_IP_HEADER=\nAUTH_TRUSTED_PROXY_CIDRS=\n' >>"$T/state-dir/.env"
expect "database unreadable" "cannot read the current signing keys" 'touch "$T/db-down"' 'rm "$T/db-down"'
expect "database backup older than 36 hours" "database backup: no success for more than 36 hours" \
  'touch -d "37 hours ago" "$T/watch/db-backup.ok"' ':'
expect "database backup never recorded" "database backup: no success has been recorded" 'rm "$T/watch/db-backup.ok"' ':'
expect "stale secrets backup" "secrets backup: no success" 'touch -d "37 hours ago" "$T/watch/secrets-backup.ok"' ':'
expect "off-host copy older than 7 days" "off-host secrets copy" 'touch -d "169 hours ago" "$T/watch/offsite/ack"' ':'
healthy; touch -d "35 hours ago" "$T/watch/db-backup.ok"; touch -d "167 hours ago" "$T/watch/offsite/ack"; watchdog
[[ $rc -eq 0 ]] && ok "ages inside the limits raise nothing" || bad "inside limits" "$out"

echo "notification"
healthy; rm "$T/watch/db-backup.ok"; watchdog; watchdog
[[ $rc -eq 1 && $(sent) -eq 1 ]] && ok "an unchanged problem is not repeated at once" || bad "dedupe" "sent=$(sent)"
touch -d "25 hours ago" "$T/watch/alerted"; watchdog
[[ $(sent) -eq 2 ]] && ok "it is repeated after a day" || bad "repeat" "sent=$(sent)"
rm "$T/watch/secrets-backup.ok"; watchdog
[[ $(sent) -eq 3 ]] && ok "a new problem is sent at once" || bad "change" "sent=$(sent)"
touch "$T/watch/db-backup.ok" "$T/watch/secrets-backup.ok"; watchdog
[[ $rc -eq 0 && $(sent) -eq 4 ]] && grep -q recovered "$T/curl.args" && ok "recovery is sent once" || bad "recovery" "$out"
watchdog; [[ $(sent) -eq 4 ]] && ok "and not again" || bad "recovery repeated"
healthy; rm "$T/watch/db-backup.ok"; touch "$T/telegram-down"; watchdog
[[ $rc -eq 2 && ! -e "$T/watch/alerted" ]] && ok "a failed send exits 2 and keeps no state" || bad "failed send" "rc=$rc"
rm "$T/telegram-down"; watchdog
[[ $rc -eq 1 && -e "$T/watch/alerted" ]] && ok "and is retried on the next run" || bad "retry" "rc=$rc"
healthy; rm "$T/watch/db-backup.ok"; mv "$T/etc/telegram.env" "$T/hold"; watchdog; mv "$T/hold" "$T/etc/telegram.env"
[[ $rc -eq 2 ]] && has "$out" "no Telegram channel configured" && ok "says when no channel is configured" || bad "unconfigured" "$out"

echo "token handling"
healthy; rm "$T/watch/db-backup.ok"; watchdog
check "the token reaches curl on stdin" grep -qF "$TOKEN" "$T/curl.stdin"
refute "the token is never an argument" grep -qF "$TOKEN" "$T/curl.args"
refute "the token is never printed" has "$out" "$TOKEN"
refute "no secret value is sent" grep -qE 'private-key-material|saml-key-material' "$T/curl.args"

printf '\n%s passed, %s failed\n' "$passed" "$failed"
[[ $failed -eq 0 ]]
