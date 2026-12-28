# P4-15: closing the partly-covered rows

Date: 2026-12-28. P4-15 stays WIP. Not deployed.

Four parallel agent sessions (two opencode, two agy) added tests for the rows marked partly in `TASKS/specs/P4-15-coverage.md`. Each new assertion was shown to fail by breaking the code and restoring it. The map is now 99 covered, 2 partly, 3 missing.

## Product bug found and fixed

A standard SAML service provider (`crewjam/saml`, a test-only dependency) rejected our assertions with `crypto/rsa: verification error`. The assertion was signed with inclusive canonicalization and then placed inside a `Response`, where it inherits the `samlp` namespace. `saml/issue.go` now signs with exclusive canonicalization. `TestMetadataIsServedAndNamesTheSigningCertificate` fails without the change.

Earlier SAML acceptance on staging did not catch this. Staging still runs the old signing code.

## Still open

Live social providers; `FuzzSignedAssertion` on a CI runner; delegated authorization latency; end to end through a real service provider; a green Phase 4 CI run; the observer wiring line in `cmd/authservice`.
