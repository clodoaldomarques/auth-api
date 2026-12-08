# Contexto Técnico — Auth API

Documento de apoio às specs, derivado de `go.mod`, `config/config.go`, `docker-compose.yaml`, `scripts/` e `Makefile`.

## Stack

| Item | Versão/configuração |
|---|---|
| Linguagem | Go 1.27.1 (`go.mod`); imagem Go 1.27.1 (`scripts/docker/api/Dockerfile`) |
| HTTP | Echo v4.16.0 |
| Persistência | AWS SDK v2 + DynamoDB (`AuthTenants`) |
| Token | `github.com/golang-jwt/jwt/v5` v5.4.0, HS256 |
| Hash de segredo | `golang.org/x/crypto/bcrypt` (custo padrão) |
| Observabilidade | OpenTelemetry 1.47 (traces) e logger Zap do `core-sdk` v0.9.0 |
| Testes | `stretchr/testify`; fakes das portas; `TestMain` com tracer noop |
| Arquitetura | Hexagonal: `internal/core/auth` + `internal/adapters/{inbound,outbound}`; composição em `cmd/main.go` |
| Gateway | Kong DB-less do `infra-local`; rota pública de token sem `jwt` |

## Configuração

| Variável | Origem | Uso |
|---|---|---|
| `APP_PORT` | `config.New()` | Porta HTTP, padrão `5003` |
| `AWS_ADDRESS`, `AWS_REGION`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` | `.env` / k8s | Cliente AWS e LocalStack |
| `AUTH_TENANTS_TABLE` | `config.New()` | Tabela de tenants, padrão `AuthTenants` |
| `JWT_SECRET` | `.env` / Secret `auth-api-secrets` | ASSINATURA HS256; **obrigatório**, `main` aborta se vazio |
| `TOKEN_TTL_SECONDS` | `config.New()` | Vida do token em segundos, padrão `3600` |
| `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_SERVICE_NAME` | `.env` / k8s | Exportação OTLP |
| `AUTH_DEMO_SECRET`, `AUTH_DEMO_SECRET_2` | `.env` | Segredos usados somente por `cmd/seed` |

`config.New()` é singleton (`sync.Once`): valores do ambiente são lidos na primeira chamada. O binário não carrega `.env` automaticamente.

## Modelo de dados

Tabela `AuthTenants`, hash key `client_id` (string), sem sort key.

| Atributo | Tipo | Notas |
|---|---|---|
| `client_id` | S | Chave de partição; identificador do cliente |
| `org_id` | S | Tenant; vira `iss` do JWT e `custom_id` do consumidor Kong |
| `client_secret_hash` | S | bcrypt; texto claro nunca é gravado |
| `active` | BOOL | `false` também retorna `401` |
| `created_at` / `updated_at` | S | RFC3339; ignorados se não parsearem |

O repositório usa `GetItem` com `ConsistentRead = true` e converte item ausente em `domain.ErrTenantNotFound`. `Health` usa `DescribeTable`.

## Ambiente local

`docker-compose.yaml` publica:

| Serviço | Porta | Papel |
|---|---|---|
| localstack | 4566 | DynamoDB (`SERVICES=dynamodb`) |
| auth-api | 5003 | Serviço HTTP |
| seed | — | Job one-shot que grava os dois tenants demo |

O hook `scripts/docker/localstack/init.sh` cria a tabela `AuthTenants` de forma idempotente (`PAY_PER_REQUEST`). O Compose sobrescreve `AWS_ADDRESS` para `http://localstack:4566` e desliga o OTel (`OTEL_EXPORTER_OTLP_ENDPOINT=""`). `make docker-up` copia `.env.example` para `.env` quando necessário.

## Deploy

- `make build version=<tag>` constrói a imagem com `scripts/docker/api/Dockerfile`, que gera `/auth-api` e `/auth-seed`.
- `make push version=<tag>` publica `<tag>` e `latest`.
- `make apply` cria/atualiza o Secret `auth-api-secrets` a partir de `JWT_SECRET` e aplica `scripts/k8s/`. A tabela `AuthTenants` é provisionada pelo `infra-local` (`make provision`, parte de `make up`), que roda `awslocal` dentro do pod do LocalStack.
- `make seed` recria o Job `auth-api-seed`; `make token` pede um token via Kong (`http://<minikube-ip>:30080/v1/auth/token`).
- O Terraform em `scripts/terraform/` permanece como referência para AWS real e está fixado em `192.168.67.2:30002` (provider e espera com `nc` no `apply.sh`); ele não faz parte do ciclo do laboratório.
- `scripts/k8s/configmap.yaml` fornece `auth-api-env`; o Deployment consome também `auth-api-secrets` e `aws-credentials`, roda com probe de liveness/readiness e imagem `clodoaldomarques/auth-api:latest`.
- O Service é `ClusterIP` na porta `5003`; o Kong do `infra-local` expõe `POST /v1/auth/token` sem `jwt` e mantém o rate limiting global.

## Verificação

```bash
go test ./...                     # suíte unitária, sem Docker/AWS/LocalStack
go build ./... && go vet ./...
make arch-check                   # guarda: core não importa adapters/infra
make test                         # go test ./... -count=1
make cover                        # grava cover.out e imprime cobertura (não abre navegador)
```

Cobertura atual: handler (sucesso, campos ausentes, JSON inválido, credencial inválida, erro interno), serviço (sucesso, credencial inválida, erro de repositório, erro do issuer), issuer (assinatura/verificação e rejeição de outro segredo), repositório (conversão de item) e servidor (liveness, readiness, rota de token registrada, rota desconhecida).

CI (`.github/workflows/ci.yml`): job `test` (build, vet, test, arch-check) e job de imagem; `v*` publica a versão exata e `latest` só em push para `main`.

## Desvios conhecidos

- **Segredo HS256 compartilhado** entre todos os tenants: no laboratório, quem conhece o segredo forja token para qualquer tenant. Produção exige um segredo por tenant ou RS256 com JWKS.
- A rota de token não tem `aud` nem `jti`; não há revogação, refresh token ou rotação de segredo no serviço.
- `TOKEN_TTL_SECONDS` não é validado: `0` produz `exp == iat` e token imediatamente expirado.
- `Issuer` usa `time.Now()` (não UTC) para `iat`/`exp`; como os claims são Unix, o efeito é apenas cosmético.
- O Terraform de referência fixa o IP do LocalStack; em outro ambiente é preciso ajustar `scripts/terraform/provider.tf` e `apply.sh`.
- O `cmd/seed` exige que a tabela exista antes da execução; no Compose o hook do LocalStack garante isso, no cluster o `make provision`/`make up` do `infra-local` garante isso.
- O seed regenera o hash bcrypt a cada execução (salt aleatório) e sobrescreve os mesmos itens; a operação é idempotente em termos de conteúdo lógico, não de bytes.
- Não há rate limiting nem lockout dentro do `auth-api`; a proteção do endpoint público vem do plugin global `rate-limiting` do Kong.
