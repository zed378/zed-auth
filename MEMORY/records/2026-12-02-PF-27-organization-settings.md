# PF-27 — Organization Settings (the part the API supports)

Date: 2026-12-02. Result: WIP on `feat/PF-27-org-settings`.

## Changed

- `/settings` edits the organization name and domain with explicit Save, for
  `ORG_OWNER` and `INSTANCE_OWNER`.
- Branding and domain verification are stated as unavailable; no control pretends
  to save them. `PlaceholderPage` had no other caller and is removed.

## Verified

Console lint, typecheck, 778 tests, build and bundle budget (new route budget 4942
bytes gzip, 4297 measured). End-to-end tests not yet run.

## Blocked on missing API

Logo upload, stored accent colour with live preview, and domain verification have no
endpoint or schema field. All four card items stay open until the backend exists;
that needs its own task.

Written by an `agy` agent (Gemini); two test faults were fixed and the checks run by
the orchestrator.
