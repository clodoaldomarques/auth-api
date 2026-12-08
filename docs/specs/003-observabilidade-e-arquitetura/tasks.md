# Tarefas: Observabilidade e Arquitetura

**Entrada**: documentos em `/specs/003-observabilidade-e-arquitetura/`

**Pré-requisitos**: `plan.md`, `spec.md`, `../platform.md`

**Convenção**: `[x]` = já implementado em `0b83c44`; `[ ]` = lacuna identificada.

## Fase 1: Setup

- [x] T001 Inicializar OTel com `otel.Start` antes da composição em `cmd/main.go`
- [x] T002 [P] Instalar tracer noop nos testes do pacote HTTP em `internal/adapters/inbound/http/server/server_test.go`
- [x] T003 [P] Definir a guarda de imports proibidos em `scripts/check-architecture.sh`

## Fase 2: Fundacional

- [x] T004 Implementar o encadeamento tracer + logger + `otelecho` em `internal/adapters/inbound/http/server/server.go`
- [x] T005 [P] Configurar `LogRequestBody: false` e `SkipPaths` de health no logger
- [x] T006 [P] Expor `ServeHTTP`, `Start` e `Shutdown` no `Server`
- [x] T007 [P] Implementar `Repository.Health` com `DescribeTable` em `internal/adapters/outbound/dynamodb/tenant_repository.go`

**Checkpoint**: middlewares e health disponíveis.

---

## Fase 3: US1 - Probes confiáveis (Prioridade: P1) 🎯 MVP

**Objetivo**: liveness independente e readiness dependente do DynamoDB.

**Teste independente**: `/health/live` → `200`; `/health/ready` → `200`/`503` conforme o fake.

- [x] T008 [US1] Implementar `Liveness` em `internal/adapters/inbound/http/server/server.go`
- [x] T009 [US1] Implementar `Readiness` com timeout de 500 ms e `HealthChecker`
- [x] T010 [US1] Injetar o repositório como `HealthChecker` em `cmd/main.go`
- [x] T011 [US1] Cobrir liveness e readiness (sucesso e falha) em `server_test.go`
- [x] T012 [US1] Configurar probes no Deployment em `scripts/k8s/deployment.yaml`

**Checkpoint**: pod reinicia e recebe tráfego corretamente.

---

## Fase 4: US2 - Trace e log sem segredo (Prioridade: P1)

**Objetivo**: correlação e traces sem expor `client_secret`.

**Teste independente**: chamar o token e inspecionar logs/traces.

- [x] T013 [US2] Adicionar `tracer.Interceptor()` e `otelecho.Interceptor()` em `server.go`
- [x] T014 [US2] Adicionar `logger.InterceptorWithConfig` com `LogRequestBody: false` em `server.go`
- [x] T015 [US2] Implementar shutdown gracioso de 25 s em `cmd/main.go`
- [ ] T016 [US2] Adicionar teste que garante ausência de `client_secret` no log do interceptor
- [ ] T017 [US2] Adicionar spans/`span.SetError` no caso de uso e repositório

**Checkpoint**: observabilidade utilizável sem vazamento de credencial.

---

## Fase 5: US3 - Regra de dependência (Prioridade: P2)

**Objetivo**: impedir que o core dependa de infraestrutura.

**Teste independente**: `make arch-check` falha ao inserir import proibido.

- [x] T018 [US3] Definir portas `TokenUseCase`, `TenantRepository`, `TokenIssuer` e `HealthChecker` em `internal/core/auth/ports/ports.go`
- [x] T019 [US3] Construir todos os adaptadores em `cmd/main.go` e injetar por construtor
- [x] T020 [US3] Rodar `make arch-check` no CI em `.github/workflows/ci.yml`
- [x] T021 [US3] Cobrir handler, serviço, issuer, repositório e servidor com testes unitários
- [ ] T022 [US3] Adicionar teste de guarda que compile um import proibido e espere falha

**Checkpoint**: arquitetura protegida e testável.

---

## Fase N: Polimento

- [ ] T023 Avaliar `go list -deps` como guarda mais robusta que `grep` em `scripts/check-architecture.sh`
- [ ] T024 Documentar o contrato de `x-cid` no `auth-api` (interceptor do core-sdk)
- [ ] T025 [P] Revisar `docs/specs/003-observabilidade-e-arquitetura/` após mudanças de middleware
- [ ] T026 Rodar `go test ./...`, `go build ./...`, `go vet ./...` e `make arch-check`

## Dependências e Ordem de Execução

- Fase 2 bloqueia as stories.
- US1 depende do `HealthChecker` implementado pelo repositório.
- US2 é independente de US1 no código, mas compartilha o servidor.
- US3 é transversal e deve continuar válida após qualquer mudança.
