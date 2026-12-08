# Plano de Implementação: Emissão de Token

**Branch**: `001-emissao-de-token` | **Data**: 2026-12-08 | **Spec**: [spec.md](spec.md)

**Entrada**: especificação derivada de `internal/adapters/inbound/http/auth/handler.go`, `internal/core/auth/application/service.go`, `internal/adapters/outbound/token/issuer.go` e `internal/adapters/outbound/dynamodb/tenant_repository.go`.

**Nota**: decisões já implementadas no código em `0b83c44`.

## Resumo

Expor um endpoint de client credentials que busca o tenant no DynamoDB, valida o segredo bcrypt e assina um JWT HS256 com `iss = org_id`. O caso de uso concentra a regra de credencial; o handler apenas traduz HTTP. O contrato de claims é o que permite ao Kong derivar o `x-tenant` confiável.

## Contexto Técnico

**Linguagem/Versão**: Go 1.27.1

**Dependências principais**: Echo v4.16.0, AWS SDK v2 (DynamoDB), `golang-jwt/jwt/v5` v5.4.0, `golang.org/x/crypto/bcrypt`, core-sdk v0.9.0

**Armazenamento**: tabela `AuthTenants`, hash key `client_id`; `GetItem` com `ConsistentRead`

**Testes**: unitários com `testify` e fakes de `TenantRepository`/`TokenIssuer`

**Plataforma alvo**: serviço HTTP em container, atrás do Kong

**Tipo de projeto**: serviço de identidade (emissor de token)

**Metas de desempenho**: não declaradas; uma leitura no DynamoDB por requisição

**Restrições**: HS256 com segredo compartilhado (lab); sem refresh/revogação; sem cache de tenant

**Escopo**: 1 endpoint, 1 caso de uso, 2 adaptadores de saída

## Verificação da Constituição

| Princípio | Situação | Evidência |
|---|---|---|
| I. Core sem infraestrutura | Passa | `application` importa apenas `domain` e `ports`; `make arch-check` |
| II. Credenciais protegidas | Passa | bcrypt em `service.go`; `ERR0003` uniforme; `LogRequestBody: false` |
| III. Contrato com o Kong | Passa | `iss = org_id` em `token/issuer.go`; um consumidor por tenant |
| IV. Configuração singleton | Passa | `config.New()` em `main`; `JWT_SECRET` obrigatório |
| V. Observabilidade no request | Passa | interceptores do core-sdk em `server.go` |
| VI. Testes determinísticos | Passa | fakes + `TestMain` com tracer noop |
| VII. Infra como código | Passa | Service `ClusterIP` + rota pública no Kong |

## Estrutura do Projeto

### Documentação (esta funcionalidade)

```text
docs/specs/001-emissao-de-token/
├── spec.md
├── plan.md
└── tasks.md
```

### Código-fonte (raiz do repositório)

```text
internal/
├── core/auth/domain/tenant.go               # Tenant, Usable, ErrTenantNotFound, TokenError
├── core/auth/ports/ports.go                 # TokenUseCase, TokenResult, TenantRepository, TokenIssuer
├── core/auth/application/service.go         # IssueToken
├── adapters/inbound/http/auth/handler.go    # CreateToken, DTOs, mapeamento de erro
├── adapters/inbound/http/server/server.go   # rota POST /v1/auth/token e middlewares
├── adapters/outbound/dynamodb/tenant_repository.go # FindByClientID, Health, tenantItem
└── adapters/outbound/token/issuer.go        # JWT HS256
cmd/main.go                                  # composição: repo + issuer + service + handler + server
```

**Decisão de estrutura**: manter a regra de credencial no caso de uso, para que o handler não conheça bcrypt nem o formato do JWT. O issuer é uma porta separada para permitir trocar HS256 por RS256 sem tocar na aplicação.

## Decisões Técnicas

- **Lookup por `client_id`**: chave de partição simples, sem GSI. `ConsistentRead` evita 401 intermitente logo após o seed.
- **Erro uniforme**: `ErrTenantNotFound`, tenant inativo, `org_id` vazio e hash divergente convergem para `domain.TokenError`. O handler só distingue `TokenError` (401) de erro inesperado (500).
- **Claims mínimas**: `iss`, `sub`, `iat`, `exp`. Não há `aud`/`jti` porque o Kong atual valida apenas assinatura e `exp`.
- **`iss = org_id`**: obrigatório para o plugin `jwt` do Kong OSS, que casa o consumidor pela key do `jwt_secret` e injeta o `custom_id` como `x-tenant`.
- **Resposta OAuth2**: `token_type` fixo em `Bearer` e `expires_in` em segundos, para reutilizar ferramentas padrão.
- **Sem normalização do segredo**: apenas `client_id` sofre `TrimSpace`; segredos são comparados byte a byte via bcrypt.

## Complexidade Conhecida

| Desvio | Por que existe | Alternativa mais simples considerada |
|---|---|---|
| Segredo HS256 compartilhado entre tenants | Simplicidade do lab e um único `JWT_SECRET` | Um segredo por tenant ou RS256 com JWKS |
| Sem `aud`, `jti`, refresh ou revogação | Escopo do laboratório; Kong valida só assinatura/`exp` | Token de curta duração + refresh, ou denylist |
| `TOKEN_TTL_SECONDS` sem validação | Leitura direta do env | Rejeitar `<= 0` no boot |
| `time.Now()` em vez de UTC no issuer | Claims são Unix; fuso não afeta o valor | `time.Now().UTC()` por consistência |
| Sem cache de tenant | Simplicidade; volume local baixo | Cache em memória com TTL curto |
| Erro de issuer/repositório vira 500 genérico | Evita vazar detalhe interno | Log estruturado com causa (já feito pelo logger) |
