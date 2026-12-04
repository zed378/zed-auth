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

You need Docker Engine with the Docker Compose plugin and GNU Make to use the commands below. The migration target runs Go from the backend module, which declares Go 1.26.11. Docker must be able to fetch the pinned images and Go modules on the first run. The repository does not specify minimum host memory, storage, or supported host operating systems.

## Start the local stack {#start}

Start Postgres, Redis, and Mailpit first. Apply the database migrations as a separate step using the local schema-owner credentials from the Compose file, then build and start the auth service.

~~~sh
make up
AUTH_MIGRATE_DSN='postgres://auth_owner:local_dev_only@localhost:5432/auth?sslmode=disable' make migrate-up
make up-all
docker compose -f deploy/docker-compose.yml ps
~~~

The local_dev_only password and HTTP issuer in the Compose file are development placeholders. Do not reuse them or expose this stack to the public internet. The migration command requires Go and connects to the Postgres port published on the host.

To stop the containers while keeping their named volumes, run make down. The Makefile's clean target removes the named volumes as well as stopping the containers, which deletes local database and secret-volume data.

## First administrator {#first-administrator}

The repository does not provide a supported operator procedure for creating the first organization and administrator. Starting the Compose stack does not create one. The passwordhash program is a developer and CI helper that prints a password hash; it is not included in the runtime image and does not create an account or organization. Do not expose a new instance as ready for use until an operator bootstrap procedure is available and documented.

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

This guide does not provide a production Compose profile, TLS proxy configuration, a first-administrator bootstrap, backup or restore tooling, or a production release and rollback procedure. The local stack exposes database ports, contains a test mail server, uses placeholder credentials, and sets local development configuration. Change those parts and supply the missing operational procedures before using any deployment with real users or data.
