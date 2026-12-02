# PF-13/15: Organization switcher directory lifecycle

Status: partially implemented continuation, 2026-11-30. Browser, live-service and manual assistive-technology acceptance remain open.

This bounded PF-13 correction follows `docs/UI-UX/03-INFORMATION-ARCHITECTURE.md`, `08-PAGE-SPECIFICATIONS.md` (organization switcher), `12-RESPONSIVE-BEHAVIOR.md`, and `13-ACCESSIBILITY.md`. The switcher is offered only while the server lists more than one administered organization. A background directory refresh must not leave its popup available after its trigger is replaced by the single-organization label.

| Chain step | Implementation and evidence |
|---|---|
| Design | Retains the existing organization label and popup; no navigation destinations or layout changes. |
| Component | `OrgSwitcher` resets an open popup when the current directory no longer allows switching. |
| State | A successful refresh from two organizations to zero or one closes the popup. Returning to two organizations keeps it closed until the user explicitly opens it. An empty successful directory also announces that the current organization is no longer administered; pending and failed reads do not make this claim. |
| Interaction | Refreshed directory results remove obsolete choices without changing the selected organization or URL. |
| API dependency | Existing paginated GET `/v1/me/organizations`, consumed by `useAdministeredOrganizations`; backend is unchanged. |
| Loading | Existing pending directory skeleton and current organization label remain. |
| Error | Existing retry banner and retained directory behavior on transient failures remain. |
| Empty | An empty directory closes the popup; the active organization's existing read still supplies its label. The existing no-administration warning remains visible even when the directory contains zero organizations. Backend evidence: `TestACallerWhoAdministersNothingGetsAnEmptyList` in `backend/internal/organization/administered_integration_test.go`. |
| Permission | Uses the server's administered-directory result. No role rules, route guards or backend permission policies change. |
| Responsive | The established header sizing and popup positioning remain. |
| Accessibility | The filter and popup choices are removed when the trigger no longer exists; a later directory expansion does not unexpectedly reopen them. Existing Escape and selection focus restoration remain covered. |
| Test | Two fetch-backed regressions in `OrgSwitcher.states.test.tsx` cover zero/one directory results, removed popup controls, retained active context and explicit reopening after restored choices. Both fail against the original code. The zero-directory case also verifies loss-of-administration feedback and its removal after access returns; this assertion failed before removing the empty-directory exclusion. |

The PF-15 relevance rules remain unchanged; this work does not claim either parent task is complete. Combined shell tests cover the existing disclosure behavior and organization-switching/focus contracts alongside this lifecycle correction.
