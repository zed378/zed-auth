---
id: consume-webhooks
title: Consume webhooks
description: Webhook delivery is planned; use the published contract after it ships.
sidebar_position: 13
---

# Consume webhooks

Webhook delivery is not available yet. The service does not currently send event
requests to customer endpoints, so there are no signing headers, retry timings, or
delivery API to configure. Do not build an integration against an assumed payload or
signature format.

The roadmap includes events such as `user.created`, `user.deactivated`, `role.assigned`,
`role.revoked`, `login.success`, and `login.failed`. When delivery ships, this guide will
document the exact event envelope, signature verification, replay protection, retry
behavior, and endpoint-management API from the implemented contract.

Until then, use the Management API to read current users, roles, and grants. See the
[generated API reference](/docs/api-reference) for endpoints that are available now.
