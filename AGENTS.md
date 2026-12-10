# AGENTS.md

## Run and verify

- `go test ./...` is the full suite: unit tests only (fakes), no Docker/AWS/LocalStack needed. `TestMain` in `internal/adapters/inbound/http/server` installs a noop tracer.
- `docs/specs/` holds the Spec Kit bundle (`constitution.md`, `platform.md`, and `001`-`003`); update the affected spec when behavior or infra changes.
- Non-interactive checks: `go build ./...`, `go vet ./...`, `go test ./... -count=1`, `make arch-check`.
- `make test` runs `go test ./... -count=1`; `make cover` writes `cover.out` and prints per-function coverage (does not open a browser).
- `make run` exports `.env` then runs `go run cmd/main.go`. Plain `go run ./cmd` does not load `.env`.
- `cmd/seed` requires the table to exist. In Docker, LocalStack's ready hook (`scripts/docker/localstack/init.sh`) creates `AuthTenants` before the seed container runs.

## Wiring and gotchas

- Flow: `cmd/main.go` builds `config.New()`, `caws.NewCustomConfig`, the DynamoDB client, `dynamodb.Repository`, `token.Issuer`, `application.Service`, the HTTP `Handler` and `server.New()`. All adapters are created once per process.
- `internal/core/auth/**` must not import adapters, AWS SDK, Echo or `config`. `make arch-check` (`scripts/check-architecture.sh`) enforces this. The core imports `golang.org/x/crypto/bcrypt` directly — hashing is part of the credential rule, not an adapter.
- `config.New()` is a `sync.Once` singleton: env values are captured on the first call; `WithX` options mutate that same instance. `APP_PORT` defaults to 5003.
- `JWT_SECRET` is required: `main` calls `logger.Fatal` when it is empty. The value must match the Kong consumer `jwt_secrets` secret.
- Token claims: `iss = org_id`, `sub = client_id`, `iat`, `exp`. Kong's `jwt` plugin matches `iss` against a `jwt_secret` key and exposes the consumer `custom_id` as `x-tenant`, so **`iss` must equal the Kong `jwt_secret` key**, not the client id.
- Every credential failure maps to `ERR0003`/`401`; do not split unknown-client vs wrong-secret errors in responses.
- `Repository` uses `ConsistentRead` on the tenant lookup and converts a missing item to `domain.ErrTenantNotFound`; `toDomain` ignores unparseable timestamps on purpose (they are informational).
- `server.Server` exposes `ServeHTTP` for tests; production uses `Start`/`Shutdown`.

## Security constraints

- This repo deliberately implements the "simple" HS256 path: one shared `JWT_SECRET` for all demo tenants. It is lab-only; a holder of the secret can mint tokens for any tenant. Do not present it as production-ready.
- Never commit `JWT_SECRET`, `.env`, Terraform state or `auth-api-secrets`. The k8s manifests reference the Secret; `make secret` creates it from `JWT_SECRET`.
- The token endpoint is reachable through Kong at `/auth-api/v1/auth/token` (NodePort `30080`) **without** the `jwt` plugin, because clients need a token before they can authenticate. The Service itself is `ClusterIP`; do not point clients at the pod directly.

## Local infra and deploy

- Docker standalone: `make docker-up` starts LocalStack, `auth-api` and a one-shot `seed` container. `make docker-down` removes volumes (DynamoDB data included). `docker-logs service=<name>` follows one service.
- Compose overrides `AWS_ADDRESS` to `http://localstack:4566` and disables OTEL. The `.env.example` keeps LocalStack on `localhost:4566` for non-Docker runs.
- Kubernetes: `make apply` creates/updates `auth-api-secrets` and runs `kubectl apply -f scripts/k8s/`. The `AuthTenants` table is provisioned by `infra-local` (`make provision`/`make up`), not by this repo. The seed Job lives in `scripts/k8s/jobs/` so the directory apply does not rerun it; use `make seed`.
- `make destroy` deletes the manifests and the seed Job. `scripts/terraform/` is reference-only for real AWS (still hardcoded to `192.168.67.2:30002`) and is not part of the lab lifecycle.
- `scripts/k8s/configmap.yaml` holds non-secret env; the deployment consumes it with `envFrom` plus `auth-api-secrets` and `aws-credentials`. The image is `clodoaldomarques/auth-api:latest`; `make build`/`push` need `version=` (no default).
- CI (`.github/workflows/ci.yml`): test job (build/vet/test/arch-check) then image job in the `DockerHub` environment. `v*` tags publish only the exact version; `latest` is published on `main` only.
