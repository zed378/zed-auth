# Phase 4 test coverage, 2026-12-14

Cases come from [P4-01 through P4-12 and P4-15](../PHASE-4-ENTERPRISE-INTEROP.md) and [the testing plan](../../docs/PLAN/11-TESTING.md). Go paths start at `backend/internal/`. Console paths start at the repository root. Console titles identify the `it` or `test` block.

**Covered** means the test asserts the stated behavior. **Partly** identifies what the assertion leaves open. **Missing** means no direct assertion was confirmed. These verdicts describe the test source. They do not certify staging or CI.

| Task | Case | Covering test | Verdict |
|---|---|---|---|
| P4-01 | Create on another owner's project | `projectgrant/projectgrant_integration_test.go:TestOnlyTheGrantingProjectsOwnerMayActOnItsGrants` | covered |
| P4-01 | Revoke outside the granting scope | `projectgrant/projectgrant_integration_test.go:TestOnlyTheGrantingProjectsOwnerMayActOnItsGrants` | covered |
| P4-01 | Invented role | `projectgrant/projectgrant_integration_test.go:TestAGrantNamesOnlyThisProjectsRoles` | covered |
| P4-01 | Role belonging to another project | `projectgrant/projectgrant_integration_test.go:TestAGrantNamesOnlyThisProjectsRoles` | covered |
| P4-01 | Self-grant indistinguishable from unknown or suspended recipient | `projectgrant/projectgrant_integration_test.go:TestAGrantMustGoToAnotherLiveOrganization` | covered |
| P4-01 | Widen an existing grant | `projectgrant/projectgrant_integration_test.go:TestAGrantOnlyEverNarrowsEvenForTheOwnerConnection` | covered |
| P4-01 | Revocation keeps history and audits once | `projectgrant/projectgrant_integration_test.go:TestRevocationIsAStatusChangeAuditedOnce` | covered |
| P4-01 | Delete a delegated role before and after revocation | `projectgrant/projectgrant_integration_test.go:TestADelegatedRoleCannotBeDeletedUntilTheGrantIsRevoked` | covered |
| P4-01 | Creation and revocation record both organizations, project, grant and roles | `projectgrant/projectgrant_integration_test.go:TestGrantAuditPreservesDelegatedScope` | covered |
| P4-01 | Revocation propagates to existing access | `authz/delegated_integration_test.go:TestRevokingTheGrantEndsDelegatedAccessImmediately` | covered |
| P4-02 | Assign outside the subset, including mixed requests | `projectgrant/subset_exhaustive_integration_test.go:TestDelegatedAssignmentExhaustiveSubsets` | covered |
| P4-02 | Reject replacement and name the disallowed and available roles | `projectgrant/delegated_integration_test.go:TestARoleTheGrantDoesNotDelegateIsRefusedByName` | covered |
| P4-02 | Assign through revoked grant | `projectgrant/delegated_integration_test.go:TestARevokedGrantRefusesEveryAssignmentAndAllowsCleanup` | covered |
| P4-02 | Assign to third organization or granting organization | `projectgrant/delegated_integration_test.go:TestOnlyTheReceivingOrganizationsOwnUsersReceiveDelegatedRoles` | covered |
| P4-02 | Narrowing rejects dropped role through both grant IDs | `projectgrant/delegated_integration_test.go:TestNarrowingByRegrantRefusesTheDroppedRoleThroughEitherGrant` | covered |
| P4-02 | Narrowing races assignment under old scope | `projectgrant/delegation_race_integration_test.go:TestDelegationRaceRevocation` | covered |
| P4-02 | Edit a direct grant's project_grant_id | `projectgrant/delegated_integration_test.go:TestTheDatabaseRefusesAnInvalidDelegatedRowFromAnyWriter` | covered |
| P4-02 | Persist and return delegated grant ID | `projectgrant/delegated_integration_test.go:TestAReceivingAdministratorAssignsADelegatedRoleAndItIsAudited` | covered |
| P4-02 | Audit delegated assignment | `projectgrant/delegated_integration_test.go:TestAReceivingAdministratorAssignsADelegatedRoleAndItIsAudited` | covered |
| P4-03 | Grant owner acts on granting project | `projectgrant/owners_integration_test.go:TestAGrantOwnerReachesNothingBeyondItsGrant` | covered |
| P4-03 | Grant owner widens own scope | `projectgrant/owners_integration_test.go:TestAGrantOwnerIsAppointedByTheReceivingOrganizationAndAssignsWithinTheGrant` | covered |
| P4-03 | Grant owner acts on another grant in same organization | `projectgrant/owners_integration_test.go:TestAGrantOwnerReachesNothingBeyondItsGrant` | covered |
| P4-03 | Exhaustive manager hierarchy | `management/hierarchy_exhaustive_test.go:TestTheHierarchyExhaustively` | covered |
| P4-03 | Receiving-side appointment, audit and delegated operations | `projectgrant/owners_integration_test.go:TestAGrantOwnerIsAppointedByTheReceivingOrganizationAndAssignsWithinTheGrant` | covered |
| P4-04 | Delegating org ID at reader and claim builder | `grant/claims_delegated_integration_test.go:TestADelegatedRoleIsClaimedWithTheDelegatingOrganization`, `oauth/token/claims_delegated_test.go:TestADelegatedRoleClaimNamesTheDelegatingOrganization` | covered |
| P4-04 | Permission checks in Part C order | `authz/delegated_integration_test.go:TestADelegatedRoleIsHonouredInTheGrantingOrganizationsProject`, `authz/delegated_context_integration_test.go:TestTheDelegatedCheckStopsAtTheStepThatFails` | covered |
| P4-04 | Org A role used in org B context | `authz/tampering_integration_test.go:TestAnEditedOrgClaimDoesNotMoveTheCaller`, `authz/delegated_context_integration_test.go:TestAnOrgARoleIsNotHonouredInOrgBsContext` | covered |
| P4-04 | Signature rejects an edited nested role org_id | `oauth/token/roleclaims_integration_test.go:TestSignatureRejectsEditedDelegatedRoleOrg` | covered |
| P4-04 | Immediate denial at authz/check | `authz/delegated_integration_test.go:TestRevokingTheGrantEndsDelegatedAccessImmediately` | covered |
| P4-04 | No access beyond TTL if invalidation is missed | `authz/delegated_integration_test.go:TestMissedGrantInvalidationEndsAtCacheTTL` | covered |
| P4-04 | Published revocation window matches TTL | `docsdrift/phase4_docs_test.go:TestTheAuthorizationGuideStatesTheDelegatedRevocationWindow` | covered |
| P4-04 | Grant creation and revocation metrics | `projectgrant/projectgrant_integration_test.go:TestRevocationIsAStatusChangeAuditedOnce` asserts the observer calls, `backend/cmd/authservice/projectgrant_observer_test.go:TestProjectGrantObserverCountsCreationAndRevocationSeparately` | covered |
| P4-04 | Delegated authorization latency target | — | missing |
| P4-05 | Flow 2 create and revoke | `console/e2e/projectgrants.spec.ts:a grant created and revoked in the console is the grant the API holds` | covered |
| P4-05 | Grant table and UI-UX/18 presentation | `console/src/pages/projectgrants.test.tsx:names the partner, the shared roles, and the roles NOT shared`, `console/src/pages/projectgrants.test.tsx:shows the creation date and names each shared role in a wrapping badge list` | covered |
| P4-05 | Impact count and typed confirmation | `console/src/pages/projectgrants.test.tsx:states the count and requires the partner's exact name when people hold roles` | covered |
| P4-05 | No roles selected uses warning | `console/src/pages/projectgrants.test.tsx:lists every project role as not shared until chosen, and warns — not danger — with none` | covered |
| P4-05 | Accessibility and responsive behavior | `console/src/pages/projectgrants.test.tsx:has no axe violations: table, form, confirmation and revocation`, `console/src/pages/projectgrants.test.tsx:tabs from project navigation to Create grant and opens the form with Enter` | covered |
| P4-06 | Hide non-granted roles | `console/src/pages/grantedprojects.test.tsx:offers the delegated roles and NOTHING else` | covered |
| P4-06 | Delegated badge names source | `console/src/pages/grantedprojects.test.tsx:marks every role as delegated, naming the organization it came from` | covered |
| P4-06 | Flow 3 assignment and removal | `console/e2e/grantedprojects.spec.ts:a delegated role assigned in the console is the grant the API holds` | covered |
| P4-06 | Ended grant names revoker and disables assignment | `console/src/pages/grantedprojects.test.tsx:keeps an ended grant listed, says who ended it, and offers no assignment` | covered |
| P4-06 | Explain empty list | `console/src/pages/grantedprojects.test.tsx:explains what a granted project is when there are none` | covered |
| P4-07 | External entity refusal | `saml/xmlsafe_test.go:TestAnExternalEntityIsRefused` | covered |
| P4-07 | DTD without entity reference | `saml/xmlsafe_test.go:TestADTDIsRefusedEvenWithNoEntityReference` | covered |
| P4-07 | Signature wrapping | `saml/verify_test.go:TestSignatureWrappingIsRefused`, `saml/verify_test.go:TestAValidSignatureOverADifferentElementIsRefused` | covered |
| P4-07 | Separate OIDC and SAML key sets | `saml/keys_integration_test.go:TestASAMLKeyIsStoredWithItsCertificateAndIsNotTheOIDCKey` | covered |
| P4-07 | Reuse OIDC session without login | `samlapi/sso_integration_test.go:TestSPInitiatedLoginWithStoredSession`, `samlapi/oidc_integration_test.go` | covered |
| P4-07 | Assertion replay | `saml/replay_integration_test.go:TestAnAssertionIsAcceptedOnceAndRefusedAfterwards` | covered |
| P4-07 | SP B rejects SP A assertion | `saml/issue_test.go:TestAnIssuedAssertionIsRefusedByAnotherServiceProvider` | covered |
| P4-07 | Billion laughs | `saml/xmlsafe_test.go:TestEntityExpansionIsRefused` | covered |
| P4-07 | Parser fuzz targets | `saml/fuzz_test.go:FuzzReadDocument`, `saml/fuzz_test.go:FuzzVerify` | covered |
| P4-08 | SP login on Redirect and POST | `samlapi/sso_integration_test.go:TestASPInitiatedLoginCompletesOnBothBindings`, `samlapi/sso_integration_test.go:TestSPInitiatedLoginWithStoredSession` | covered |
| P4-08 | IdP initiation off by default | `samlapi/sso_integration_test.go:TestIdPInitiatedIsRefusedUnlessTheRegistrationOptsIn` | covered |
| P4-08 | Opted-in IdP assertion has no InResponseTo | `samlapi/sso_integration_test.go:TestIdPInitiatedDeliversAnAssertionWithNoInResponseTo` | covered |
| P4-08 | Deliver only to registered ACS | `samlapi/sso_integration_test.go:TestSPInitiatedLoginWithStoredSession` | covered |
| P4-08 | Echo RelayState unchanged | `samlapi/sso_integration_test.go:TestASPInitiatedLoginCompletesOnBothBindings` | covered |
| P4-08 | Reject oversized RelayState | `samlapi/sso_integration_test.go:TestIdPInitiatedRefusesAnOversizedRelayState` | covered |
| P4-08 | SLO absent from metadata and explicitly denied | `samlapi/sso_integration_test.go:TestMetadataIsServedAndNamesTheSigningCertificate`, `samlapi/sso_integration_test.go:TestSingleLogoutRefusesWithAReason` | covered |
| P4-08 | Audit SAML token issuance | `samlapi/sso_integration_test.go:TestAnIssuedAssertionIsAuditedAsAnIssuedToken` | covered |
| P4-09 | Create from XML via API and console | `application/saml_integration_test.go:TestASamlApplicationIsCreatedFromItsMetadata`, `console/src/pages/samlapplications.test.tsx:sends the metadata and nothing OIDC` | covered |
| P4-09 | Create manually via API and console | `application/saml_integration_test.go:TestASamlApplicationIsCreatedFromManualFields`, `console/src/pages/samlapplications.test.tsx:sends the fields, and not the metadata, when the details are entered` | covered |
| P4-09 | Uploaded metadata passes XML gate | `application/saml_integration_test.go:TestUploadedMetadataIsRefusedByTheXmlGate` | covered |
| P4-09 | Standard SP consumes published metadata | `samlapi/sso_integration_test.go:TestMetadataIsServedAndNamesTheSigningCertificate` | covered |
| P4-09 | Certificate expiry warning | `application/saml_integration_test.go:TestACertificateNearingExpiryIsReportedAsExpiringSoon`, `console/src/pages/samlapplications.test.tsx:warns about a certificate the service says is expiring, in words` | covered |
| P4-09 | Publish current and next signing keys | `samlapi/keys_integration_test.go:TestPublishedCarriesTheKeyThatWillSignAsWellAsTheOneThatDoes`, `saml/metadata_multikey_test.go:TestMetadataAdvertisesTheKeyThatWillSignAsWellAsTheOneThatDoes` | covered |
| P4-09 | Persist signing and IdP switches and explain consequences | `application/saml_integration_test.go:TestTheTwoSwitchesAreSettableThroughTheApi`, `console/src/pages/samlapplications.test.tsx:says what each switch costs, beside the switch` | covered |
| P4-10 | Google, Microsoft and GitHub end to end | `social/provider_integration_test.go:TestProviderRoundTripWithRedisStateAndTLS`, `login/social_integration_test.go:TestSocialHostedFlowWithPostgresAndRedis` | partly |
| P4-10 | Unverified email cannot take over account | `social/provider_test.go:TestOIDCProviderVerifiesClaimsAndRejectsAbuse`, `login/social_integration_test.go:TestSocialHostedRefusalsDoNotCreateAccountsOrSessions`, `login/social_provider_integration_test.go:TestSocialEmailCollision` | covered |
| P4-10 | Provider ID token replay | `social/provider_test.go:TestOIDCProviderVerifiesClaimsAndRejectsAbuse`, `login/social_integration_test.go:TestSocialHostedFlowWithPostgresAndRedis`, `social/provider_integration_test.go:TestProviderRoundTripWithRedisStateAndTLS` | covered |
| P4-10 | Provider email changes to another user's email | `social/provider_integration_test.go:TestProviderEmailChangeKeepsOriginalAccount` | covered |
| P4-10 | Callback bypass of allowed_login_methods | `login/social_integration_test.go:TestSocialHostedRefusalsDoNotCreateAccountsOrSessions` | covered |
| P4-10 | Local user and normal grant handling | `login/social_integration_test.go:TestSocialHostedFlowWithPostgresAndRedis`, `login/social_provider_integration_test.go:TestSocialAdapterToIssuedTokens` | covered |
| P4-10 | Secrets configured by reference | `config/social_test.go:TestSocialConfigurationRejectsPartialOrUnsafeCredentials`, `config/social_test.go:TestSocialConfigurationLoadsReferences` | covered |
| P4-10 | Provider in token amr | `login/social_integration_test.go:TestSocialHostedFlowWithPostgresAndRedis`, `login/social_provider_integration_test.go:TestSocialAdapterToIssuedTokens` | covered |
| P4-11 | Authenticated link, including revocation during redirect | `account/identities_integration_test.go:TestAccountIdentitiesAbuseCasesAndAuditAtomicity`, `login/link_integration_test.go:TestSocialLinkAbuseCasesWithPostgresAndRedis` | covered |
| P4-11 | Preserve last login method even on concurrent unlink | `social/link_integration_test.go:TestStoreUnlinkTwoStatementGuardPreventsReadCommittedDoubleUnlink`, `social/link_integration_test.go:TestStoreUnlinkDoesNotCountPasskeyAsPrimaryMethod` | covered |
| P4-11 | Email collision prompts authentication | `social/provider_integration_test.go:TestVerifiedEmailCollisionLeavesGoogleSubjectUnlinked`, `login/social_integration_test.go:TestUnlinkedGoogleSubjectPromptsForLocalSignIn`, `login/social_provider_integration_test.go:TestSocialEmailCollision` | covered |
| P4-11 | Match stable provider subject | `social/store_integration_test.go:TestIdentityLookupUsesBothProviderAndSubject`, `social/provider_integration_test.go:TestProviderEmailChangeKeepsOriginalAccount` | covered |
| P4-11 | Audit link | `login/link_integration_test.go:TestSocialLinkEndToEndAndIdempotentWithPostgresAndRedis` | covered |
| P4-11 | Audit unlink | `account/identities_integration_test.go:TestAccountIdentitiesLifecycleAndAudit` | covered |
| P4-11 | Linked identities in account settings | `console/src/pages/linkedidentities.test.tsx:lists linked providers with link time and offers link actions only for unlinked available providers` | covered |
| P4-12 | Internal, loopback and link-local destinations | `webhook/ssrf_test.go:TestNonPublicAddressesAreRefusedAtRegistration`, `webhook/ssrf_test.go:TestNonPublicAddressesAreRefusedAtDelivery` | covered |
| P4-12 | DNS rebinding | `webhook/webhook_test.go:TestTransportReResolvesAtDialTimeAndRejectsDNSRebinding` | covered |
| P4-12 | Signed and timestamped payload | `webhook/receiver_integration_test.go:TestRealReceiverGetsOneSignedRedactedEventPerAuditWrite` | covered |
| P4-12 | Retry bound, disablement and single notice | `webhook/receiver_integration_test.go:TestRealReceiverFailuresStopAtTheBoundAndDisableTheEndpointOnce` | covered |
| P4-12 | Queue before network delivery | `webhook/receiver_integration_test.go:TestRealReceiverGetsOneSignedRedactedEventPerAuditWrite` | covered |
| P4-12 | Redact passwords, tokens and nested attributes | `webhook/receiver_integration_test.go:TestRealReceiverGetsOneSignedRedactedEventPerAuditWrite`, `webhook/webhook_test.go:TestDeliverSignsTimestampAndRedactsSensitivePayload` | covered |
| P4-12 | Organization admin can read delivery log | `webhook/api_test.go:TestEndpointAPISecretAndLifecycle`, `webhook/receiver_integration_test.go:TestAdminReadsDeliveryLogThroughManagementChain` | covered |
| P4-12 | Cross-tenant payload disclosure | `webhook/receiver_integration_test.go:TestRealReceiverGetsOneSignedRedactedEventPerAuditWrite`, `webhook/receiver_integration_test.go:TestConcurrentPendingDeliveriesNeverCrossTenants` | covered |
| P4-12 | Amplification through webhook-generated events | `webhook/webhook_test.go:TestWebhookEventType`, `webhook/worker_test.go:TestWorkerRateLimit`, `webhook/receiver_integration_test.go:TestWebhookAmplificationIsExcludedAndBounded` | covered |
| P4-15 | Exhaustive subset unit test in isolation | `projectgrant/subset_exhaustive_integration_test.go:TestDelegatedAssignmentExhaustiveSubsets`, `projectgrant/subset_exhaustive_test.go:TestRequireAssignableExhaustiveSubsets` | covered |
| P4-15 | Create grant, accept delegated role, reject another | `projectgrant/delegated_integration_test.go:TestARoleTheGrantDoesNotDelegateIsRefusedByName` | covered |
| P4-15 | SP-initiated HTTP login with Postgres and Redis | `samlapi/sso_integration_test.go:TestSPInitiatedLoginWithStoredSession` | covered |
| P4-15 | Hosted callback with Postgres and Redis | `login/social_integration_test.go:TestSocialHostedFlowWithPostgresAndRedis`, `login/social_integration_test.go:TestSocialHostedRefusalsDoNotCreateAccountsOrSessions` | covered |
| P4-15 | E2E Flow 2 | `console/e2e/projectgrants.spec.ts:a grant created and revoked in the console is the grant the API holds` | covered |
| P4-15 | E2E Flow 3 | `console/e2e/grantedprojects.spec.ts:a delegated role assigned in the console is the grant the API holds` | covered |
| P4-15 | E2E through a real SP fixture | — | missing |
| P4-15 | Receiving organization cannot exceed subset | `projectgrant/subset_exhaustive_integration_test.go:TestDelegatedAssignmentExhaustiveSubsets` | covered |
| P4-15 | Revocation immediately invalidates access | `authz/delegated_integration_test.go:TestRevokingTheGrantEndsDelegatedAccessImmediately` | covered |
| P4-15 | Narrowing, revocation and concurrent assignment | `projectgrant/delegated_integration_test.go:TestNarrowingByRegrantRefusesTheDroppedRoleThroughEitherGrant`, `projectgrant/delegation_race_integration_test.go:TestDelegationRaceRevocation` | covered |
| P4-15 | SAML parser fuzzing in CI | `saml/fuzz_test.go:FuzzReadDocument`, `saml/fuzz_test.go:FuzzVerify`, `backend/internal/saml/fuzz_test.go:FuzzSignedAssertion`; CI run 52253061491 | covered |
| P4-15 | Dedicated webhook destination tests | `webhook/ssrf_test.go:TestNonPublicAddressesAreRefusedAtDelivery`, `webhook/webhook_test.go:TestTransportReResolvesAtDialTimeAndRejectsDNSRebinding` | covered |
| P4-15 | Green Phase 4 CI run | CI run 52253061491 on `dbcbbe8`, 2026-12-28 | covered |

## Limits of the evidence

**Update 2026-12-28.** The rows marked covered today close most of the gaps listed below, which describe the state on 2026-12-14. Still open: live Google, Microsoft and GitHub accounts, the delegated authorization latency target and an end-to-end run through a real service provider. Grant metrics are tested at the adapter; the line that wires it in `cmd/authservice` is not. ([record](../../MEMORY/records/2026-12-28-P4-15-coverage-gaps.md))

- P4-01 to P4-04. Grants narrow by revocation and replacement. The race test covers the old grant's revocation in both orders. The cached authorization test updates Postgres and calls `InvalidateGrant` itself. It proves the next check denies access after invalidation. The HTTP revocation hook and missed-invalidation TTL remain unverified. ADR-025 leaves cross-organization token issuance open. The edited organization test changes a top-level claim. It does not exercise the nested delegated claim or prove the order of all checks.
- P4-05 and P4-06. The console tests check controls, API state and accessibility. The full visual specification and responsive layouts need separate verification.
- P4-07 to P4-09. The new Redirect test uses a SAML application and creates the session through the production manager. It checks the registered form action, signature, audience, released email and Redis entry. It skips the OIDC browser flow. The existing two-binding fixture uses a `web` application, static sessions and a fixture certificate. The metadata endpoint has its own certificate assertion. No independent SP consumes the response in these tests.
- P4-10 and P4-11. Hosted HTTP tests use fake providers. Adapter tests use local TLS. The session assertions cover user, organization and methods. Issued token `amr`, normal grant claims and live providers remain open. Wrong nonce and spent callback state are separate checks. The tests do not replay the identical ID token across two fresh exchanges. Google rejects unverified email. Microsoft can omit verification. The hosted refusal test does not supply a colliding unverified address. Authenticated linking checks the owner, while the unauthenticated collision prompt remains unverified.
- P4-12. The event mapping uses `user.deactivated` where the card goal names `user.deleted`. The receiver checks password and token examples. The request builder test covers nested attributes. Concurrent pending deliveries in two tenants and the admin log with the full management chain need direct checks. Endpoint lifecycle events are excluded from the mapping and worker throttling defers deliveries. A receiver generating a new subscribed business event is a separate case.
- P4-15. The 225 combinations run through the API. The card also requests an isolated unit test. The [earlier record](../../MEMORY/records/2026-12-14-P4-15-PF-15-delegation-ssrf-disclosure.md) reports local fuzzing and pending CI. The open rows preclude a claim that every abuse case passed.
