# Tarefas: Emissão de Token

**Entrada**: documentos em `/specs/001-emissao-de-token/`

**Pré-requisitos**: `plan.md`, `spec.md`, `../platform.md`

**Convenção**: `[x]` = já implementado em `0b83c44`; `[ ]` = lacuna identificada.

## Fase 1: Setup

- [x] T001 Definir `Tenant`, `Usable`, `ErrTenantNotFound` e `TokenError` em `internal/core/auth/domain/tenant.go`
- [x] T002 [P] Definir `TokenUseCase`, `TokenResult`, `TenantRepository` e `TokenIssuer` em `internal/core/auth/ports/ports.go`
- [x] T003 [P] Registrar `POST /v1/auth/token` em `internal/adapters/inbound/http/server/server.go`

## Fase 2: Fundacional

- [x] T004 Implementar `Repository.FindByClientID` com `ConsistentRead` em `internal/adapters/outbound/dynamodb/tenant_repository.go`
- [x] T005 [P] Implementar `token.Issuer.Issue` com HS256 e claims `iss`/`sub`/`iat`/`exp` em `internal/adapters/outbound/token/issuer.go`
- [x] T006 [P] Definir `tokenRequest`/`TokenResponse` e o mapeamento de erros HTTP em `internal/adapters/inbound/http/auth/handler.go`
- [x] T007 Montar repositório, issuer, serviço, handler e servidor em `cmd/main.go`

**Checkpoint**: dependências disponíveis para o caso de uso.

---

## Fase 3: US1 - Trocar credenciais por token (Prioridade: P1) 🎯 MVP

**Objetivo**: emitir um JWT válido para um tenant ativo com segredo correto.

**Teste independente**: `POST /v1/auth/token` com `demo-client`/`demo-secret` → `200` com `access_token` e `org_id`.

- [x] T008 [US1] Implementar `Service.IssueToken` em `internal/core/auth/application/service.go`
- [x] T009 [US1] Implementar `Handler.CreateToken` com bind, validação e resposta OAuth2 em `internal/adapters/inbound/http/auth/handler.go`
- [x] T010 [US1] Emitir `iss = org_id`, `sub = client_id`, `iat` e `exp` em `internal/adapters/outbound/token/issuer.go`
- [x] T011 [US1] Testar sucesso e claims no handler, serviço e issuer (`*_test.go`)
- [ ] T012 [US1] Adicionar teste de contrato que decodifica o JWT retornado pelo handler e compara `iss`/`sub`

**Checkpoint**: endpoint utilizável com os tenants semeados.

---

## Fase 4: US2 - Rejeição uniforme (Prioridade: P1)

**Objetivo**: não revelar se o cliente existe, está inativo ou errou o segredo.

**Teste independente**: chamar o endpoint com cliente inexistente, tenant inativo e segredo errado; todas as respostas devem ser `401 ERR0003`.

- [x] T013 [US2] Converter `ErrTenantNotFound` em `TokenError` em `internal/core/auth/application/service.go`
- [x] T014 [US2] Rejeitar tenant inativo ou sem `org_id` via `Tenant.Usable()` em `internal/core/auth/application/service.go`
- [x] T015 [US2] Comparar o segredo com bcrypt e tratar divergência como `TokenError` em `internal/core/auth/application/service.go`
- [x] T016 [US2] Mapear `TokenError` para `401 ERR0003` sem detalhes em `internal/adapters/inbound/http/auth/handler.go`
- [x] T017 [US2] Cobrir credencial inválida no teste do serviço (`TestIssueToken_InvalidCredentials`)
- [ ] T018 [US2] Adicionar teste explícito para tenant inativo e para `org_id` vazio

**Checkpoint**: falhas de credencial indistinguíveis.

---

## Fase 5: US3 - Validação da requisição (Prioridade: P2)

**Objetivo**: devolver erros de formato claros sem tocar em credencial.

**Teste independente**: corpo malformado → `400 ERR0001`; campos ausentes ou em branco → `400 ERR0002`.

- [x] T019 [US3] Mapear falha de bind para `400 ERR0001` em `internal/adapters/inbound/http/auth/handler.go`
- [x] T020 [US3] Normalizar `client_id` com `TrimSpace` e validar campos obrigatórios em `internal/adapters/inbound/http/auth/handler.go`
- [x] T021 [US3] Mapear erro inesperado para `500 ERR0004` em `internal/adapters/inbound/http/auth/handler.go`
- [x] T022 [US3] Cobrir JSON inválido, campos ausentes e erro interno no teste do handler

**Checkpoint**: contrato de erro completo.

---

## Fase N: Polimento

- [ ] T023 Validar `TOKEN_TTL_SECONDS > 0` no boot em `config/config.go`/`cmd/main.go`
- [ ] T024 Padronizar timestamps do issuer para UTC em `internal/adapters/outbound/token/issuer.go`
- [ ] T025 Avaliar claim `aud` e rotação de segredo/RS256 (fora do escopo do lab)
- [ ] T026 [P] Revisar `docs/specs/001-emissao-de-token/` após mudanças de contrato
- [ ] T027 Rodar `go test ./...`, `go build ./...`, `go vet ./...` e `make arch-check`

## Dependências e Ordem de Execução

- Fase 2 bloqueia as stories.
- US2 depende do lookup e da comparação bcrypt implementados em US1.
- US3 é independente de US1/US2 no código, mas compartilha o mesmo handler.
- T023–T025 são melhorias isoladas e exigem teste de regressão.
