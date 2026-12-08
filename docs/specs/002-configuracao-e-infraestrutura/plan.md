# Plano de Implementação: Configuração e Infraestrutura

**Branch**: `002-configuracao-e-infraestrutura` | **Data**: 2026-12-08 | **Spec**: [spec.md](spec.md)

**Entrada**: especificação derivada de `config/config.go`, `cmd/main.go`, `cmd/seed/main.go`, `docker-compose.yaml`, `Makefile`, `scripts/terraform/`, `scripts/k8s/` e da configuração do Kong em `infra-local`.

**Nota**: decisões já implementadas no código e nos manifests em `0b83c44`.

## Resumo

Montar o ambiente do emissor de token em três formas: Compose (LocalStack + serviço + seed), Minikube (`infra-local` provisiona os recursos; este repo aplica Deployment + Service `ClusterIP`) e gateway (rota pública de token no Kong). A configuração é lida por um singleton; segredos vêm de `.env` ou Secret e nunca são versionados.

## Contexto Técnico

**Linguagem/Versão**: Go 1.27.1; imagem multi-stage `golang:1.27.1-alpine` → `alpine:3.20`

**Dependências principais**: Echo, AWS SDK v2, core-sdk (config AWS/OTel)

**Armazenamento**: DynamoDB `AuthTenants` (provisionado pelo `infra-local` via `awslocal`; Terraform de referência com IP fixo)

**Testes**: não há teste de infraestrutura; a verificação é manual via Compose/Minikube

**Plataforma alvo**: container em Kubernetes (Minikube) e Docker Compose

**Tipo de projeto**: serviço HTTP com infraestrutura local

**Metas de desempenho**: não declaradas

**Restrições**: recursos do lab provisionados pelo `infra-local`; Terraform fixo em `192.168.67.2:30002` apenas como referência; Service `ClusterIP`; token público apenas no Kong

**Escopo**: 1 tabela, 1 ConfigMap, 2 Secrets, 1 Deployment, 1 Service, 1 seed Job, 1 rota Kong

## Verificação da Constituição

| Princípio | Situação | Evidência |
|---|---|---|
| I. Core sem infraestrutura | Passa | `config` e adapters só em `cmd`/`adapters` |
| II. Credenciais protegidas | Passa | `JWT_SECRET` em Secret; seed grava hash bcrypt |
| III. Contrato com o Kong | Passa | rota `auth-token` sem `jwt`; consumidores por `org_id` |
| IV. Configuração singleton | Passa | `config.New()` com `sync.Once` |
| V. Observabilidade no request | Passa | `otel:4317` no ConfigMap do cluster |
| VI. Testes determinísticos | Passa (escopo) | infra validada manualmente, não na suíte |
| VII. Infra como código | Passa | Compose, Terraform de referência, manifests, Makefiles e `infra-local/scripts/localstack/provision.sh` |

## Estrutura do Projeto

### Documentação (esta funcionalidade)

```text
docs/specs/002-configuracao-e-infraestrutura/
├── spec.md
├── plan.md
└── tasks.md
```

### Código-fonte e infraestrutura

```text
config/config.go                      # singleton de ambiente e defaults
cmd/main.go                           # validação de JWT_SECRET + composição
cmd/seed/main.go                      # tenants demo, bcrypt e PutItem
docker-compose.yaml                   # LocalStack + auth-api + seed
scripts/docker/api/Dockerfile         # /auth-api e /auth-seed
scripts/docker/localstack/init.sh     # cria AuthTenants (ready.d)
scripts/terraform/dynamo.tf           # tabela AuthTenants (referência para AWS real)
scripts/terraform/provider.tf         # endpoint fixo 192.168.67.2:30002 (referência)
scripts/terraform/apply.sh            # espera LocalStack com nc (referência)
../infra-local/scripts/localstack/provision.sh # provisiona AuthTenants no lab
scripts/k8s/configmap.yaml            # auth-api-env
scripts/k8s/deployment.yaml           # Deployment + probes
scripts/k8s/service.yaml              # ClusterIP 5003
scripts/k8s/jobs/seed-job.yaml        # Job auth-api-seed
Makefile                              # docker-up, run, apply, secret, seed, token
../infra-local/minikube/kong/configmap.yaml # service auth-api, rota sem jwt
```

**Decisão de estrutura**: manter o seed como comando separado no mesmo contexto de build, para reutilizar `config` e o cliente AWS sem duplicar dependências. O Job fica fora de `scripts/k8s/` para que o `kubectl apply` do diretório não o reexecute a cada deploy.

## Decisões Técnicas

- **ConfigMap + Secrets**: configuração não secreta em `auth-api-env`; `JWT_SECRET` em `auth-api-secrets` (criado por `make secret`); credenciais AWS no `aws-credentials` externo, compartilhado com os outros serviços.
- **Service `ClusterIP`**: o único caminho HTTP externo é o Kong. Chamadas diretas ao pod ficam restritas a debug/port-forward.
- **Rota pública de token**: o service `auth-api` no Kong não recebe `jwt`/`request-transformer`; os plugins globais (`correlation-id`, `rate-limiting`) continuam valendo.
- **Seed fora do apply**: `make seed` recria o Job com `--ignore-not-found`, aplica e aguarda conclusão; isso evita rodar o seed em todo deploy.
- **Tabela por ambiente**: no lab, o `infra-local` usa `awslocal` (`PAY_PER_REQUEST`) e roda a cada `make up`, porque o LocalStack community não persiste estado; o Compose usa o hook `ready.d`; o Terraform de referência usa `PROVISIONED` 5/5. O contrato de chave é idêntico.
- **Imagem única**: o Dockerfile compila os dois binários e o Job sobrescreve o comando para `/auth-seed`.
- **Segredos demo**: `AUTH_DEMO_SECRET`/`AUTH_DEMO_SECRET_2` ficam no `.env` local e no `auth-api-secrets` do cluster; não são valores de produção.

## Complexidade Conhecida

| Desvio | Por que existe | Alternativa mais simples considerada |
|---|---|---|
| Terraform com IP fixo do Minikube | Mantido como referência para AWS real | Variável `LOCALSTACK_ENDPOINT` |
| Capacidade da tabela difere entre lab, Compose e Terraform | `awslocal`/hook usam `PAY_PER_REQUEST`; IaC usa 5/5 | Alinhar todos em `PAY_PER_REQUEST` |
| Seed no mesmo Secret da aplicação | Simplicidade do lab | Secret separado só com segredos demo |
| Sem teste automatizado de infra | Custo alto no lab | Teste de fumaça opcional no CI |
| `make destroy` remove só manifests; recursos do lab são do `infra-local` | Separação de responsabilidade | Comando único de teardown |
