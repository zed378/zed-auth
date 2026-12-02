# PF-24/25/26: invitation validation, profile editing and audit date bounds

Date: 2026-11-30. Three parallel sessions, each capped at 20 turns, advanced isolated console slices.

PF-24 adds advisory asynchronous invitation email availability using the existing paginated organization user search. It compares normalized addresses exactly, keeps the input editable, ignores stale results after edits, and leaves the invitation POST authoritative for races and conflicts. Six focused user-form tests pass.

PF-25 adds an explicit-save profile editor to User Detail. It uses the generated PATCH operation, shared form validation and server field mapping, trims values, updates the detail cache, invalidates the user list, announces success, and restores focus after cancel. Two focused component tests pass. A service-backed browser test covers the API round-trip and URL-backed tab history but requires the configured E2E environment to run.

PF-26 corrects date-only audit-log upper bounds. The events API treats `to` as exclusive, so the console now sends the next UTC midnight and includes events through `23:59:59.999Z`. Six focused audit-log tests pass.

Combined focused validation passes 48 tests across the affected Account, Overview, dialog, Users, User Detail and Audit Log suites. Console lint, TypeScript, production build, documentation checks (188 documents), and whitespace checks pass. The live service-backed E2E and manual acceptance remain open. No backend or OpenAPI contract changes were made.
