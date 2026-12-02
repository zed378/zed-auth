#!/usr/bin/env bash
#
# Archives the secrets directory and environment file, verifies the archive, and
# keeps two copies: a root-only one on this host, and an encrypted one for
# off-host collection (P0-20, PG-29, docs/PLAN/15: "signing keys backed up
# separately from the database, with restricted access").
#
# Runs as root: the secrets belong to the service's uid and are mode 0400.
# The environment file is parsed, never sourced: it is writable by the operator
# account and this runs with more privilege than that file should carry.

set -Eeuo pipefail
umask 077

readonly SECRETS_DIR="${AUTH_SECRETS_DIR:-/home/infra/auth-state/secrets}"
readonly ENV_FILE="${AUTH_ENV_FILE:-/home/infra/auth-state/.env}"
readonly LOCAL_DIR="${ZW_LOCAL_DIR:-/var/backups/zed-auth-secrets}"
readonly OFFSITE_DIR="${ZW_OFFSITE_DIR:-/var/backups/zed-auth-offsite}"
readonly OFFSITE_GROUP="${ZW_OFFSITE_GROUP:-infra}"
readonly RECIPIENT="${ZW_RECIPIENT:-/etc/zed-auth-watch/backup-recipient.pem}"
readonly STATE_DIR="${ZW_STATE_DIR:-/var/lib/zed-auth-watch}"
readonly POSTGRES="${ZW_POSTGRES_CONTAINER:-zedauth-postgres-1}"
readonly RETENTION_DAYS="${ZW_RETENTION_DAYS:-30}"

die() { printf 'SECRETS BACKUP FAILED: %s\n' "$*" >&2; exit 1; }
trap 'die "aborted at line $LINENO"' ERR

# Reads KEY=value or KEY='value' without evaluating anything.
env_value() {
  sed -n "s/^$1=//p" "$ENV_FILE" | tail -1 | sed "s/^'\(.*\)'$/\1/; s/^\"\(.*\)\"$/\1/"
}

[[ -d "$SECRETS_DIR" ]] || die "$SECRETS_DIR does not exist"
[[ -n "$(find "$SECRETS_DIR" -maxdepth 1 -type f -print -quit)" ]] || die "$SECRETS_DIR is empty"
[[ -s "$ENV_FILE" ]] || die "$ENV_FILE is missing or empty"

env_name=$(env_value AUTH_ENV)
[[ "$env_name" =~ ^[a-z]+$ ]] || die "AUTH_ENV is missing or not a plain word"

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

mkdir -p "$work/stage/secrets" "$work/check"
cp -p "$SECRETS_DIR"/* "$work/stage/secrets/"
cp -p "$ENV_FILE" "$work/stage/env"
tar -cf "$work/archive.tar" -C "$work/stage" secrets env

# --- verify by extracting ----------------------------------------------------

tar -xf "$work/archive.tar" -C "$work/check"
diff -r "$SECRETS_DIR" "$work/check/secrets" >/dev/null || die "the archived secrets differ from the source"
cmp -s "$ENV_FILE" "$work/check/env" || die "the archived environment file differs from the source"

# An archive that matches an incomplete directory is still incomplete. Check it
# against what the deployment says it needs.
refs=$(docker exec "$POSTGRES" psql -U auth_owner -d auth -tAc \
  "select private_key_ref from signing_keys where status = 'current'" </dev/null) \
  || die "cannot read the current signing keys from the database"
[[ -n "$refs" ]] || die "the database names no current signing key"
while IFS= read -r key; do
  value=$(env_value "$key")
  [[ "$value" == file:* ]] && refs+=$'\n'"$value"
done < <(sed -n 's/^\([A-Z0-9_]*_REF\)=.*/\1/p' "$ENV_FILE")

while IFS= read -r ref; do
  [[ -z "$ref" ]] && continue
  [[ "$ref" == file:* ]] || die "unsupported secret reference: ${ref%%:*}:"
  [[ -s "$work/check/secrets/${ref##*/}" ]] || die "referenced secret ${ref##*/} is not in the archive"
done <<<"$refs"

# --- store -------------------------------------------------------------------

stamp=$(date -u +%Y%m%dT%H%M%SZ)
name="${env_name}-${stamp}.tar"

install -d -m 0700 "$LOCAL_DIR"
install -m 0600 "$work/archive.tar" "$LOCAL_DIR/$name"

if [[ -s "$RECIPIENT" ]]; then
  install -d -m 0750 "$OFFSITE_DIR"
  chgrp "$OFFSITE_GROUP" "$OFFSITE_DIR"
  openssl cms -encrypt -binary -aes-256-gcm -outform DER \
    -in "$work/archive.tar" -out "$work/archive.cms" "$RECIPIENT"
  install -m 0640 -g "$OFFSITE_GROUP" "$work/archive.cms" "$OFFSITE_DIR/$name.cms"
  find "$OFFSITE_DIR" -maxdepth 1 -name "${env_name}-*.tar.cms" -mtime "+$RETENTION_DAYS" -delete
else
  echo "no recipient certificate at $RECIPIENT: no off-host copy was produced" >&2
fi

find "$LOCAL_DIR" -maxdepth 1 -name "${env_name}-*.tar" -mtime "+$RETENTION_DAYS" -delete

install -d -m 0755 "$STATE_DIR"
touch "$STATE_DIR/secrets-backup.ok"
echo "secrets backup verified: $LOCAL_DIR/$name ($(tar -tf "$LOCAL_DIR/$name" | grep -c '^secrets/.') secret files)"
