# Constituição — Auth API

> Derivada da implementação em `0b83c44` (2026-12-08). Registra o estado atual do projeto.

## Princípios Fundamentais

### I. O core não conhece infraestrutura (NÃO NEGOCIÁVEL)

O fluxo é `cmd/main.go` (composition root) → `internal/adapters/inbound/http/{server,auth}` (Echo, rotas, DTOs) → `internal/core/auth/application` (caso de uso) → `internal/core/auth/domain` (entidade e erros). As portas ficam em `internal/core/auth/ports`; os adaptadores de saída em `internal/adapters/outbound/{dynamodb,token}`. O core nunca importa adapters, AWS SDK, Echo, `config` ou `core-sdk/pkg/aws`; `make arch-check` (`scripts/check-architecture.sh`) falha se isso acontecer. Os adaptadores são construídos uma única vez em `cmd/main.go` e injetados por construtor.

### II. Credenciais nunca em texto claro e nunca vazam por resposta

O segredo do cliente é comparado com `client_secret_hash` (bcrypt) e nunca é persistido em claro. Toda falha de credencial — cliente inexistente, tenant inativo, `org_id` vazio ou segredo errado — retorna o mesmo `domain.TokenError`, mapeado para `401 ERR0003`. O endpoint não revela qual etapa falhou. O interceptor de log é configurado com `LogRequestBody: false`, porque o corpo contém `client_secret`.

### III. O contrato é com o Kong, não com os serviços

O `auth-api` emite HS256 com `iss = org_id`, `sub = client_id`, `iat` e `exp`. O plugin `jwt` do Kong valida assinatura e `exp` e casa o consumidor pelo `iss`, que precisa ser a key de um `jwt_secret`; o `custom_id` do consumidor vira o header confiável `x-tenant`. Por isso o segredo HS256 é compartilhado entre `auth-api` e Kong, e o Kong precisa de **um consumidor por tenant**. O `auth-api` não valida JWT: ele é o emissor. A rota `POST /v1/auth/token` é a única pública do gateway, sem o plugin `jwt`.

### IV. Configuração por ambiente, com singleton explícito

`config.New()` usa `sync.Once`: variáveis de ambiente são capturadas na primeira chamada e opções `WithX` alteram a mesma instância (usadas em testes). O binário não lê `.env`; `make run` e o Compose fazem isso. `JWT_SECRET` é obrigatório: `main` chama `logger.Fatal` quando está vazio. Nenhum segredo é versionado; no cluster ele vive no Secret `auth-api-secrets`, criado por `make secret`.

### V. Observabilidade e health fazem parte do serviço

`otel.Start` inicializa o tracing antes de montar o servidor. Todo request passa pelos interceptores de tracer, logger e `otelecho` do `core-sdk`. `/health/live` é independente de dependências; `/health/ready` consulta o DynamoDB (`DescribeTable`) com timeout de 500 ms e responde `503` em falha. O shutdown é gracioso com timeout de 25 s.

### VI. Testes unitários determinísticos

A suíte é `go test ./...`, somente unitária, com `testify` e fakes das portas. `TestMain` do pacote HTTP instala um tracer noop, eliminando a dependência de um coletor OTEL. Não há testes de integração na suíte padrão; o fluxo completo é exercitado manualmente via Compose ou Minikube. `scripts/check-architecture.sh` protege a regra de dependência.

### VII. Infraestrutura como código, com gateway na borda

`docker-compose.yaml`, `scripts/terraform/`, `scripts/k8s/` e `scripts/docker/` descrevem o ambiente. No laboratório, a tabela `AuthTenants` é provisionada pelo `infra-local` (`make provision`/`make up`, via `awslocal` dentro do pod do LocalStack); o Compose usa `localhost:4566` e o cluster `localstack:4566`. O Terraform continua no repositório como referência para AWS real e está fixado em `192.168.67.2:30002`. O Service da aplicação é `ClusterIP`; o único acesso HTTP externo é o Kong do `infra-local`, que expõe `/v1/auth/token` sem JWT.

## Restrições e Convenções

- Go conforme `go.mod` (1.27.1); a imagem usa `golang:1.27.1-alpine` e binário estático (`CGO_ENABLED=0`), publicando `/auth-api` e `/auth-seed`.
- Portas têm nomes de intenção: `TokenUseCase`, `TenantRepository`, `TokenIssuer`, `HealthChecker`.
- O handler (`internal/adapters/inbound/http/auth/handler.go`) apenas converte JSON e delega; validação de credencial fica no caso de uso.
- Erros HTTP usam `{"code": "...", "error": "..."}`: `ERR0001` body inválido, `ERR0002` campo ausente, `ERR0003` credenciais inválidas, `ERR0004` erro interno.
- `TokenResult` segue o formato OAuth2 (`access_token`, `token_type`, `expires_in`, `org_id`).
- O seed (`cmd/seed`) grava os dois tenants de demonstração de forma idempotente por sobrescrita; segredos vêm de `AUTH_DEMO_SECRET`/`AUTH_DEMO_SECRET_2`.
- `TOKEN_TTL_SECONDS` é interpretado como segundos; não há validação de valor positivo.
- O segredo HS256 compartilhado é um atalho de laboratório: qualquer portador do segredo pode forjar token para qualquer tenant. Produção exige um segredo por tenant ou RS256 com JWKS.

## Fluxo de Desenvolvimento

1. Especificar a mudança em `docs/specs/`.
2. Ajustar entidade/erros em `internal/core/auth/domain/` quando a regra mudar.
3. Atualizar `ports/ports.go` se uma porta mudar.
4. Implementar caso de uso em `application/`, adaptadores em `adapters/` e DTOs no handler.
5. Rodar `go test ./...`, `go build ./...`, `go vet ./...` e `make arch-check`.

## Governança

Esta constituição registra o estado atual. Alterações de arquitetura, de contrato de token ou de infraestrutura devem atualizar este arquivo, a spec afetada e o `plan.md` correspondente na mesma mudança. Complexidade adicional (novo adapter, novo endpoint ou novo claim) precisa ser justificada na seção *Complexidade Conhecida* do plano.

**Versão**: 1.0 | **Ratificada**: 2026-12-08 | **Última alteração**: 2026-12-08
