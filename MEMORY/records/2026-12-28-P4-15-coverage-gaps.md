# P4-15: closing the partly-covered rows

Date: 2026-12-28. P4-15 stays WIP. Not deployed.

Four parallel agent sessions (two opencode, two agy) added tests for the rows marked partly in `TASKS/specs/P4-15-coverage.md`. Each new assertion was shown to fail by breaking the code and restoring it. The map was 99 covered, 2 partly, 3 missing; CI run 52253061491 on `dbcbbe8` was green and ran `FuzzSignedAssertion`, so it is now 101 covered, 1 partly, 2 missing.

## Product bug found and fixed

A standard SAML service provider (`crewjam/saml`, a test-only dependency) rejected our assertions with `crypto/rsa: verification error`. The assertion was signed with inclusive canonicalization and then placed inside a `Response`, where it inherits the `samlp` namespace. `saml/issue.go` now signs with exclusive canonicalization. `TestMetadataIsServedAndNamesTheSigningCertificate` fails without the change.

Earlier SAML acceptance on staging did not catch this. Staging still runs the old signing code.

## Still open

Live social providers; delegated authorization latency; end to end through a real service provider; the observer wiring line in `cmd/authservice`.
