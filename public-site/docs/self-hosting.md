---
id: self-hosting
slug: self-hosting
title: Self-hosting
---

# Self-hosting {#self-hosting}

This guide describes the local Docker Compose stack in this repository. It is useful for development and evaluation. It is not a production deployment recipe.

## What runs {#what-runs}

The stack is defined in deploy/docker-compose.yml:

| Service | Image or build | Published ports |
|---|---|---|
| postgres | postgres:17.2-alpine | 5432:5432 |
| redis | redis:7.4-alpine | 6379:6379 |
| mailpit | axllent/mailpit:v1.21 | 1025:1025 for SMTP; 8025:8025 for the web UI |
| authservice | Built from backend/Dockerfile with VERSION=local | 8080:8080 |

Postgres stores application data in the postgres_data named volume. Redis uses redis_data. The service's signing-key files use the auth_secrets named volume. The Compose file publishes the database ports on the host and sends mail to Mailpit, a test mail server.

The service's separate admin listener defaults to 127.0.0.1:9090 and is not published by this Compose file. It is not the public HTTP listener.

## Requirements {#requirements}

You need Docker Engine with the Docker Compose plugin (including --wait support), GNU Make, a POSIX shell, and curl to use the commands below. The migration target runs Go from the backend module, which declares Go 1.26.11. Docker must be able to fetch the pinned images and Go modules on the first run. The repository does not specify minimum host memory, storage, or supported host operating systems.

## Start the local stack {#start}

Run these commands from the repository root in a POSIX shell (including Git Bash). Start the databases and Mailpit, migrate as the schema owner, then build the image and create a signing key before starting the service. Use an empty database; do not run the E2E seed script, which creates test users and organizations.

~~~sh
# Prevent Git Bash from rewriting container paths; harmless on Linux.
export MSYS_NO_PATHCONV=1 MSYS2_ARG_CONV_EXCL='*'
docker compose -f deploy/docker-compose.yml up -d --wait postgres redis mailpit
AUTH_MIGRATE_DSN='postgres://auth_owner:local_dev_only@localhost:5432/auth?sslmode=disable' make migrate-up
docker compose -f deploy/docker-compose.yml build authservice

# The nonroot runtime user needs ownership of the signing-key directory.
docker volume create --label com.docker.compose.project=zed-auth --label com.docker.compose.volume=auth_secrets zed-auth_auth_secrets
docker run --rm -v zed-auth_auth_secrets:/s alpine:3.21 chown -R 65532:65532 /s
docker compose -f deploy/docker-compose.yml run --rm --no-deps \
  -e AUTH_MIGRATE_DSN='postgres://auth_owner:local_dev_only@postgres:5432/auth?sslmode=disable' \
  -e AUTH_SECRETS_DIR=/etc/zed-auth/secrets \
  --entrypoint /keyctl authservice generate
docker compose -f deploy/docker-compose.yml run --rm --no-deps \
  -e AUTH_MIGRATE_DSN='postgres://auth_owner:local_dev_only@postgres:5432/auth?sslmode=disable' \
  --entrypoint /keyctl authservice rotate
~~~

The volume ownership step lets UID 65532 write private keys. Generate and rotate here are initial setup steps, not commands to repeat on each startup. The service loads its signing-key cache at startup.

Bootstrap mandates MFA by default. Before starting the service, generate its 32-byte MFA seal key in the same volume and export the reference Compose passes to the service and operator containers. Preserve the key across restarts so enrolled factors remain readable. Never print or commit a key value.

~~~sh
# Generate once and preserve the key across restarts; never print it.
docker run --rm -v zed-auth_auth_secrets:/s alpine:3.21 sh -c \
  '[ -s /s/mfa-seal-key ] || head -c 32 /dev/urandom > /s/mfa-seal-key; chown 65532:65532 /s/mfa-seal-key; chmod 400 /s/mfa-seal-key'
export AUTH_MFA_SEAL_KEY_REF='file:/etc/zed-auth/secrets/mfa-seal-key'
~~~

For a local evaluation without the MFA mandate, skip the MFA key block and add `-require-mfa=false` to the bootstrap command below. With the mandate enabled, bootstrap refuses an empty AUTH_MFA_SEAL_KEY_REF; the service needs a resolvable key for enrollment. Start the service and wait for readiness:

~~~sh
docker compose -f deploy/docker-compose.yml up -d --wait authservice
curl -fsS http://localhost:8080/readyz
docker compose -f deploy/docker-compose.yml ps
~~~

If you configure the MFA key after startup, export its reference and repeat the service startup command to recreate the container with that environment.

The local_dev_only password and HTTP issuer in the Compose file are development placeholders. Do not reuse them or expose this stack to the public internet. The migration command requires Go and connects to the Postgres port published on the host.

To stop the containers while keeping their named volumes, run make down. The Makefile's clean target removes the named volumes as well as stopping the containers, which deletes local database and secret-volume data.

## First administrator {#first-administrator}

Run bootstrap-admin with the schema-owner credential, passed only to this one-off operator container. Keep AUTH_MIGRATE_DSN out of the running service's environment. Compose supplies AUTH_ISSUER as http://localhost:8080 and passes the exported AUTH_MFA_SEAL_KEY_REF.

~~~sh
docker compose -f deploy/docker-compose.yml run --rm --no-deps \
  -e AUTH_MIGRATE_DSN='postgres://auth_owner:local_dev_only@postgres:5432/auth?sslmode=disable' \
  --entrypoint /bootstrap-admin authservice \
  -email admin@example.test -console-url http://localhost:4173 \
  -org default -display-name 'Local administrator'
~~~

The command atomically creates an instance (or reuses the single empty instance), an organization, an invited user without a password, INSTANCE_OWNER and ORG_OWNER manager roles, and a console project with a SPA application, together with audit events. The organization name defaults to default when `-org` is omitted; `-display-name` is optional. By default, the organization created by bootstrap-admin requires MFA enrollment at the first sign-in, with no grace period. Passing `-require-mfa=false` creates the organization without an MFA mandate. An MFA mandate enabled by an organization later retains the usual 14-day grace period (`authn.MFAGracePeriod`).

The console URL must be an absolute HTTPS origin, or HTTP on a loopback host for local use. It cannot contain user information, a path other than /, a query, a fragment, or a wildcard; a trailing slash is removed. AUTH_ISSUER is required and follows the same scheme rule. The SPA registers /auth/callback and /auth/silent redirects, post-logout URLs with and without a trailing slash, the console origin, and authorization_code and refresh_token grants. Use localhost consistently rather than mixing it with 127.0.0.1.

The command prints entity ids, the console client id, expiry, and a one-time link at AUTH_ISSUER's /password/set path. Open that link and choose a password. It expires in **one hour** and can only be used once. It is printed once to stdout, not emailed; only its hash is stored. Treat the link as a credential and keep it out of logs and source control. There is no password flag or environment input. If the link expires or is lost before a password is set, issue a replacement:

~~~sh
docker compose -f deploy/docker-compose.yml run --rm --no-deps \
  -e AUTH_MIGRATE_DSN='postgres://auth_owner:local_dev_only@postgres:5432/auth?sslmode=disable' \
  --entrypoint /bootstrap-admin authservice \
  -reissue-link -email admin@example.test
~~~

Reissue retires unused invite tokens and works only for an INSTANCE_OWNER who has never set a password. It cannot reset an established administrator's password or recover a lost MFA factor. If you lose your authenticator and all recovery codes, bootstrap-admin cannot recover access to your account.

Bootstrap only works on an empty database: it refuses if any user, organization, or manager role exists, if more than one instance exists, or if the connection uses the runtime role instead of the table owner. There is no force option; it cannot add a second administrator to an existing deployment. Apply migrations first. There is still **no API to manage manager roles**; bootstrap does not add one.

After setting the password, build the console with the printed client id (a public identifier, not a secret). Node.js 22 or newer and npm are required. These Vite variables are baked into the bundle; changing them requires rebuilding.

~~~sh
cd console
npm ci
# Replace this placeholder with the console client id printed by bootstrap-admin.
CONSOLE_CLIENT_ID='REPLACE_WITH_PRINTED_CLIENT_ID'
VITE_AUTH_ISSUER='http://localhost:8080' \
VITE_AUTH_CLIENT_ID="$CONSOLE_CLIENT_ID" \
VITE_API_BASE_URL='http://localhost:8080' npm run build
npm run preview -- --host localhost --port 4173 --strictPort
~~~

Open http://localhost:4173 and sign in with the email and password you just set. If the default organization MFA mandate remains enabled, complete the hosted MFA registration before sign-in finishes: enroll an authenticator, confirm its code, and store the recovery codes securely. The console must use the same origin passed to `-console-url`.

## Configuration and secrets {#configuration-and-secrets}

The Compose file sets AUTH_ENV to local, AUTH_ISSUER to an HTTP localhost URL, AUTH_HTTP_ADDR to :8080, points the service to its Postgres and Redis containers, and routes SMTP to Mailpit. It also sets debug logging. These values are for local development only.

The service requires AUTH_ISSUER, AUTH_POSTGRES_DSN, and AUTH_REDIS_ADDR at runtime. The migration command uses a separate AUTH_MIGRATE_DSN for the schema-owner connection. Keep the migration credential separate from the application's database role.

The secrets resolver supports file: and env: references. It rejects empty secret values and, when strict permissions are enabled, rejects secret files readable by group or other users. Vault and cloud secret-manager schemes named in the code are not implemented. The Compose database passwords are committed local placeholders, and its named secret volume is not a production secret-management system. Before real use, provision unique credentials and signing keys outside source control, restrict their access, and use a deployment-specific secret mechanism supported by the service.

## TLS and network exposure {#tls}

This Compose stack serves HTTP on port 8080 and does not configure a TLS terminator. AUTH_ISSUER is set to an HTTP localhost value. There is no production reverse-proxy or TLS configuration supplied by this stack.

Before real use, configure HTTPS termination and certificate renewal in infrastructure you operate, set the issuer to the public HTTPS issuer URL, and prevent direct public access to the service listener. Remove the host-published Postgres and Redis ports and keep both services on a private network. Replace Mailpit with a real SMTP relay and configure its supported secure URL. Set AUTH_ENV and logging for the deployed environment rather than copying the local values. Configure proxy-related settings only for a proxy whose forwarding behavior you control.

## Backup {#backup}

The repository does not provide a supported backup command or backup storage configuration. The named Postgres volume persists across make down, but persistence on the same host is not a backup. The deployment plan calls for database backups in a separate failure domain and separate protection for signing keys; this Compose stack does not implement those procedures.

Before storing real data, arrange an independent database backup process and protect the matching signing keys separately. Define retention and access controls, and verify that backups can be read in an isolated environment.

## Restore {#restore}

The repository does not provide a supported restore command or a tested restore runbook for this Compose stack. Do not treat recreating a container or retaining its named volume as a restore plan. A restore must use a verified database backup and the matching signing-key set, and must be tested in an isolated environment before the instance handles real data.

## Upgrade and migrations {#upgrade}

The Makefile exposes migrations through make migrate-up. The command reads AUTH_MIGRATE_DSN and connects as the schema-owner role. Migrations are not run automatically when the service starts. For a local checkout, apply migrations before rebuilding the service:

~~~sh
AUTH_MIGRATE_DSN='postgres://auth_owner:local_dev_only@localhost:5432/auth?sslmode=disable' make migrate-up
make up-all
~~~

For any instance with data you need to keep, first have a verified backup and restore procedure. Review the migration and compatibility requirements before updating the service. The repository's migration target is a local development helper, not a complete production release or rollback process.

## What this guide does not cover {#not-covered}

This guide does not provide a production Compose profile, TLS proxy configuration, backup or restore tooling, or a production release and rollback procedure. The local stack exposes database ports, contains a test mail server, uses placeholder credentials, and sets local development configuration. Change those parts and supply the missing operational procedures before using any deployment with real users or data.
