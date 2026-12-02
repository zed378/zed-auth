# P0-20 — Secrets backup and backup watchdog

Template: `docs/PLAN/19-FEATURE-SPECIFICATION-TEMPLATE.md`. Closes `PG-29`
recommendations 1 to 3 and `BL-01` for the staging VM.

## 1. Business Objective

Losing the secrets directory must not mean losing the signing keys, and nobody
should find out nine days later that backups stopped
([2026-11-26 record](../../MEMORY/records/2026-11-26-P0-14-staging-state-recovery.md)).

## 2. User / System Actors

The VM operator (root), two systemd timers, a Telegram chat the operator owns,
and the operator's Windows PC, which collects the off-host copy.

## 3. Functional Requirements

- F-1 A daily job archives the secrets directory and the environment file.
- F-2 The archive is verified by extracting it and comparing every file, and by
  checking that every `current` signing key and every `file:` secret reference in
  the environment file is in it.
- F-3 A copy readable by root only is kept outside `auth-state`.
- F-4 A second copy is encrypted to a public certificate for off-host collection.
  The private key is never on the VM.
- F-5 The Windows PC collects the newest encrypted copy, checks its SHA-256 and
  acknowledges it.
- F-6 An hourly watchdog reports: environment file or secrets missing; a
  referenced key file missing; the running service mounted on a removed secrets
  directory; no verified database backup or secrets backup in 36 hours; no
  acknowledged off-host copy in 7 days.
- F-7 It sends a Telegram message when the set of problems changes, repeats it
  daily while problems remain, and sends one message on recovery. A failed send is
  retried on the next run.

## 4. Non-Functional Requirements

Each job finishes in under a minute on the current data. Thirty days of copies
are kept. No new packages on the VM (`bash`, `openssl`, `curl`, `docker`).

## 5. Dependencies

`zed-auth-backup.service` records its success. A Telegram bot and chat, created
by the operator. A rollback blocks nothing.

## 6. Database Changes

None. The watchdog and archive job read `signing_keys`.

## 7. API Contract

None.

## 8. Frontend Changes

None.

## 9. Backend Changes

None. Shell scripts and systemd units in `deploy/vm/watch/`.

## 10. Authorization Rules

Jobs run as root. Installed scripts are root-owned under
`/usr/local/lib/zed-auth`, so editing the checkout does not change what root
runs. The PC's SSH key is limited by `restrict,command=` to listing, reading and
acknowledging encrypted archives; it cannot get a shell, forward ports, or read
the root-only copy.

## 11. Validation

The pull gate accepts only `latest`, `get <name>` and `ack <name> <sha256>`, with
the name matching a fixed pattern. The bot token and chat id are checked for
format before being stored.

## 12. Error Handling

A failed archive or verification exits non-zero and records no success, so the
watchdog reports it as stale. A failed Telegram send leaves the alert state
unchanged and exits 2.

## 13. Edge Cases

No recipient certificate: the local copy is still made and the missing off-host
copy is reported. Docker or the database unavailable: reported, not skipped.
`auth-state` absent: reported; the watchdog's own configuration and state live
outside it.

## 14. Abuse Cases

- A stolen PC pull key reads only ciphertext.
- A path or shell metacharacter in a gate command is refused and not evaluated.
- The environment file is parsed, never sourced, by the root jobs.
- The bot token is never on a command line or in output (`ps`, journal).
- Alert text carries no secret values.
- A stolen encrypted copy is useless without the off-VM private key.

## 15. Logging / Audit Requirements

Job output goes to the journal. No `events` rows: these act on the host, not the
service.

## 16. Security Controls

AES-256-GCM through `openssl cms`; root-only plaintext copy at mode 0600
(`docs/PLAN/15` "separately, with restricted access"); `deploy/SECRETS.md` backup
key stored off the VM.

## 17. Testing Strategy

`scripts/test-vm-watch.sh` runs the scripts against a temporary tree with stub
`docker` and `curl`: each F-6 condition raises an alert (and the healthy tree
raises none), deduplication, retry and recovery, token absent from arguments and
output, archive round trip with decryption, missing key detected, and gate
refusals. Runs in CI.

## 18. Acceptance Criteria

On staging: both jobs succeed; the PC holds a copy that decrypts and matches the
VM's secrets; the watchdog is quiet on a healthy system and reports a simulated
fault; a test message arrives in Telegram.

## 19. Definition of Done

Section 18, tests green in CI, runbook written, backlog updated.

## 20. Implementation Sequence

Tests and scripts, units, installer, PC script, runbook, then staging.

## 21. Rollback Strategy

`systemctl disable --now` the two new timers, remove the pull key line from
`authorized_keys`, and unregister the scheduled task. Nothing else changes.

## 22. Technical Risks

The watchdog runs on the machine it watches: a dead or unreachable VM sends
nothing. The PC collects only while it is on. The database dumps stay on the VM
disk; this change moves only the secrets off-host.
