# Tarefas: Configuração e Infraestrutura

**Entrada**: documentos em `/specs/002-configuracao-e-infraestrutura/`

**Pré-requisitos**: `plan.md`, `spec.md`, `../platform.md`

**Convenção**: `[x]` = já implementado em `0b83c44`; `[ ]` = lacuna identificada.

## Fase 1: Setup

- [x] T001 Implementar `config.New()` singleton com defaults de `APP_PORT`, `AUTH_TENANTS_TABLE` e `TOKEN_TTL_SECONDS` em `config/config.go`
- [x] T002 [P] Validar `JWT_SECRET` no boot em `cmd/main.go`
- [x] T003 [P] Definir `.env.example` com as variáveis local, demo e de OTel

## Fase 2: Fundacional

- [x] T004 Implementar `cmd/seed` com dois tenants demo, bcrypt e `PutItem` em `cmd/seed/main.go`
- [x] T005 [P] Criar a tabela `AuthTenants` via Terraform em `scripts/terraform/dynamo.tf`
- [x] T006 [P] Criar a tabela via hook `ready.d` do LocalStack em `scripts/docker/localstack/init.sh`
- [x] T007 [P] Construir `/auth-api` e `/auth-seed` na mesma imagem em `scripts/docker/api/Dockerfile`

**Checkpoint**: configuração e armazenamento disponíveis.

---

## Fase 3: US1 - Ambiente local (Prioridade: P1) 🎯 MVP

**Objetivo**: subir Compose e obter token sem passos manuais.

**Teste independente**: `make docker-up` e `POST localhost:5003/v1/auth/token`.

- [x] T008 [US1] Definir LocalStack, `auth-api` e `seed` em `docker-compose.yaml`
- [x] T009 [US1] Sobrescrever `AWS_ADDRESS` e desligar OTel no Compose
- [x] T010 [US1] Copiar `.env.example` quando `.env` não existe no `make docker-up`
- [x] T011 [US1] Documentar o fluxo local no README

**Checkpoint**: fluxo de token reproduzível localmente.

---

## Fase 4: US2 - Cluster e gateway (Prioridade: P1)

**Objetivo**: deploy no Minikube com acesso somente pelo Kong.

**Teste independente**: `make apply && make token` retorna um JWT.

- [x] T012 [US2] Configurar `scripts/terraform/provider.tf` e `apply.sh` para o LocalStack do Minikube
- [x] T013 [US2] Criar ConfigMap `auth-api-env` em `scripts/k8s/configmap.yaml`
- [x] T014 [US2] Criar Deployment com probes, recursos e `envFrom` em `scripts/k8s/deployment.yaml`
- [x] T015 [US2] Declarar Service `ClusterIP` na porta 5003 em `scripts/k8s/service.yaml`
- [x] T016 [US2] Criar o Secret `auth-api-secrets` no alvo `make secret`
- [x] T017 [US2] Expor `POST /v1/auth/token` sem `jwt` no Kong em `infra-local/minikube/kong/configmap.yaml`
- [x] T018 [US2] Apontar `make token` para o Kong (`:30080`)
- [ ] T019 [US2] Adicionar `NetworkPolicy` ou documentar explicitamente que chamadas diretas ao Service são apenas para debug

**Checkpoint**: token obtido pela borda e aceito nas rotas autenticadas.

---

## Fase 5: US3 - Seed repetível (Prioridade: P2)

**Objetivo**: recriar os tenants demo sem duplicar itens.

**Teste independente**: `make seed` duas vezes; conferir dois itens.

- [x] T020 [US3] Criar Job `auth-api-seed` em `scripts/k8s/jobs/seed-job.yaml`
- [x] T021 [US3] Recriar/aguardar o Job no alvo `make seed`
- [x] T022 [US3] Sobrescrever os mesmos `client_id` no seed (idempotente por conteúdo)
- [ ] T023 [US3] Documentar que o hash bcrypt muda a cada execução

**Checkpoint**: ambiente recuperável sem recriar a tabela.

---

## Fase N: Polimento

- [ ] T024 Tornar o endpoint do LocalStack configurável no Terraform (`LOCALSTACK_ENDPOINT`)
- [ ] T025 Alinhar capacidade da tabela entre Compose (`PAY_PER_REQUEST`) e Terraform (5/5)
- [ ] T026 Separar segredos demo do Secret da aplicação
- [ ] T027 [P] Revisar `docs/specs/002-configuracao-e-infraestrutura/` após mudanças de deploy
- [ ] T028 Rodar `make apply` e `make token` em um cluster limpo como teste de fumaça

## Dependências e Ordem de Execução

- Fase 2 bloqueia US1 e US2.
- US2 depende do Terraform e da tabela; US3 depende da tabela existente.
- T024–T026 são melhorias independentes de infraestrutura.
