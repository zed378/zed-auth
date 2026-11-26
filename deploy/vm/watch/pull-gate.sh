#!/usr/bin/env bash
#
# The only thing the off-host collector's SSH key can run (P0-20):
#
#   restrict,command="/usr/local/lib/zed-auth/pull-gate.sh" ssh-ed25519 ...
#
#   latest                  name and SHA-256 of the newest encrypted archive
#   get <name>              its bytes
#   ack <name> <sha256>     the collector holds a verified copy
#
# The request is matched, never evaluated.

set -euo pipefail

readonly OFFSITE_DIR="${ZW_OFFSITE_DIR:-/var/backups/zed-auth-offsite}"
readonly ACK_DIR="${ZW_ACK_DIR:-/var/lib/zed-auth-watch/offsite}"
readonly NAME='[a-z]+-[0-9]{8}T[0-9]{6}Z\.tar\.cms'

request="${SSH_ORIGINAL_COMMAND:-}"
refuse() { echo "refused" >&2; exit 1; }

newest() {
  find "$OFFSITE_DIR" -maxdepth 1 -type f -name '*.tar.cms' -printf '%f\n' |
    grep -E "^${NAME}$" | sort -t- -k2 | tail -1
}

if [[ "$request" == "latest" ]]; then
  name=$(newest) || true
  [[ -n "${name:-}" ]] || { echo "no archive" >&2; exit 1; }
  printf '%s %s\n' "$name" "$(sha256sum "$OFFSITE_DIR/$name" | cut -d' ' -f1)"
elif [[ "$request" =~ ^get\ (${NAME})$ ]]; then
  exec cat -- "$OFFSITE_DIR/${BASH_REMATCH[1]}"
elif [[ "$request" =~ ^ack\ (${NAME})\ ([0-9a-f]{64})$ ]]; then
  name=${BASH_REMATCH[1]}
  sum=${BASH_REMATCH[2]}
  [[ "$(sha256sum "$OFFSITE_DIR/$name" | cut -d' ' -f1)" == "$sum" ]] || refuse
  # Only the newest counts: acknowledging an old file says nothing about today.
  [[ "$name" == "$(newest)" ]] || refuse
  printf '%s\n' "$name" >"$ACK_DIR/ack"
  echo "acknowledged"
else
  refuse
fi
