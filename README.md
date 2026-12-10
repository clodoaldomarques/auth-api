# Auth API

> Token issuer for the Ledger platform: exchanges client credentials for a signed JWT.

## Overview

`auth-api` is the identity service of the workspace. It stores tenants (clients) in
DynamoDB, checks the client secret against a bcrypt hash and signs an HS256 JWT.
Downstream services never see the client credentials: they only receive the trusted
`x-tenant` header that Kong injects after validating the token.

## Architecture

```text
cmd/                                   composition root and graceful shutdown
cmd/seed/                              demo tenant seeder (LocalStack)
config/                                env-backed configuration singleton
internal/
  core/auth/domain/                    Tenant entity and errors
  core/auth/application/               token issuing service
  core/auth/ports/                     TokenUseCase, TenantRepository, TokenIssuer, HealthChecker
  adapters/inbound/http/               Echo router, token handler, DTOs
  adapters/outbound/dynamodb/          AuthTenants repository and HealthChecker
  adapters/outbound/token/             HS256 JWT signer
scripts/                               Dockerfile, Terraform, k8s manifests, arch-check
```

`make arch-check` fails if `internal/core` imports adapters, AWS SDK, Echo or
`config`.

## Token flow

```text
client ──POST /v1/auth/token {client_id, client_secret}──▶ auth-api
                                                             │ DynamoDB: AuthTenants
                                                             │ bcrypt compare
                                                             ▼
                                              JWT HS256 { iss=org_id, sub=client_id, exp }

client ──Authorization: Bearer <jwt>──▶ Kong ──▶ services
                                         │ validates signature + exp
                                         │ x-tenant = consumer custom_id (== org_id)
```

The `iss` claim is the organization id, which must match a `jwt_secret` key on the
Kong consumer; the consumer `custom_id` is the tenant injected downstream. This is
why the Kong configuration needs one consumer per tenant.

## HTTP API

The service listens on `APP_PORT` (default `5003`).

| Method | Path | Description |
|---|---|---|
| `GET` | `/health/live` | Liveness probe |
| `GET` | `/health/ready` | Checks DynamoDB (500 ms timeout) |
| `POST` | `/v1/auth/token` | Exchange client credentials for a token → `200` |

Request:

```json
{ "client_id": "demo-client", "client_secret": "demo-secret" }
```

Response:

```json
{
  "access_token": "<jwt>",
  "token_type": "Bearer",
  "expires_in": 3600,
  "org_id": "TN-12345678"
}
```

Error codes: `ERR0001` malformed body, `ERR0002` missing field (both `400`),
`ERR0003` invalid credentials (`401`), `ERR0004` internal error (`500`). Every
credential failure returns the same `ERR0003` so the endpoint does not reveal
whether the client exists.

## DynamoDB

Table `AuthTenants`, partition key `client_id` (string).

| Attribute | Type | Notes |
|---|---|---|
| `client_id` | S | Partition key |
| `org_id` | S | Tenant id; becomes the JWT `iss` and Kong `custom_id` |
| `client_secret_hash` | S | bcrypt hash; plaintext is never stored |
| `active` | BOOL | Disabled tenants get `401` |
| `created_at` / `updated_at` | S | RFC3339 |

`cmd/seed` writes two demo tenants (`demo-client` / `demo-client-2`). The demo
secrets come from `AUTH_DEMO_SECRET` and `AUTH_DEMO_SECRET_2`.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `APP_PORT` | `5003` | HTTP port |
| `AWS_ADDRESS` | — | LocalStack endpoint (`http://localstack:4566` in the cluster) |
| `AWS_REGION` | — | AWS region |
| `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` | — | Required by the shared AWS helper |
| `AUTH_TENANTS_TABLE` | `AuthTenants` | DynamoDB table |
| `JWT_SECRET` | — | **Required.** HS256 secret shared with Kong consumers |
| `TOKEN_TTL_SECONDS` | `3600` | Token lifetime |

`JWT_SECRET` is never committed. In the cluster it lives in the `auth-api-secrets`
Secret created by `make secret`.

## Run locally

```bash
cp .env.example .env
make docker-up          # LocalStack + auth-api + seed
curl -s -X POST localhost:5003/v1/auth/token \
  -H 'Content-Type: application/json' \
  -d '{"client_id":"demo-client","client_secret":"demo-secret"}'
make docker-down
```

Without Docker, with a reachable DynamoDB/LocalStack:

```bash
make run                # exports .env then go run cmd/main.go
go run ./cmd/seed       # after the table exists
```

## Verify

```bash
go build ./...
go vet ./...
go test ./... -count=1
make arch-check
```

Tests are unit-only (fakes): no Docker, AWS or LocalStack required. `TestMain` in the
HTTP package installs a noop tracer.

## Documentation

Reverse-engineered specs in Spec Kit format (`spec.md`/`plan.md`/`tasks.md`) live in
[`docs/specs/`](docs/specs/README.md), together with `constitution.md` and `platform.md`:

| Spec | Scope |
|---|---|
| [`001-emissao-de-token`](docs/specs/001-emissao-de-token/spec.md) | Client credentials → JWT, claims and Kong contract |
| [`002-configuracao-e-infraestrutura`](docs/specs/002-configuracao-e-infraestrutura/spec.md) | Config, `AuthTenants`, seed, Compose, Terraform and k8s |
| [`003-observabilidade-e-arquitetura`](docs/specs/003-observabilidade-e-arquitetura/spec.md) | Health, tracing/logging, ports/adapters and `arch-check` |

## Deploy (lab)

The lab resources (`AuthTenants`) are owned by `infra-local`, which runs
`make provision` (part of `make up`) inside the LocalStack pod. `scripts/terraform/`
stays in this repo as a reference for real AWS and is no longer part of the lab flow.

```bash
make apply              # auth-api-secrets + kubectl apply
make seed               # runs the seed Job
make token              # POST /auth-api/v1/auth/token via Kong (NodePort 30080)
```

Or, from `infra-local`: `make up` runs the whole chain (infra, resources, apps
and the auth seed). The Service is `ClusterIP`; Kong exposes
`POST /auth-api/v1/auth/token` without the `jwt` plugin because clients need a
token before they can call anything else. Every other application route goes
through Kong with JWT validation.

## Security notes

- HS256 with a **shared** secret is a lab shortcut: anyone holding the secret can
  mint a token for any tenant. Production should use one secret per tenant or RS256
  (`auth-api` holds the private key, Kong consumes the public key).
- Client secrets are bcrypt hashes; rotation means replacing `client_secret_hash`.
- The token endpoint is intentionally the only route without JWT in the Kong gateway; rate limiting still applies.
