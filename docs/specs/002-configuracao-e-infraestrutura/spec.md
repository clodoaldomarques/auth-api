# Especificação da Funcionalidade: Configuração e Infraestrutura

**Branch da funcionalidade**: `002-configuracao-e-infraestrutura`

**Criado**: 2026-12-08

**Status**: Rascunho (derivado do código em `0b83c44`)

**Entrada**: engenharia reversa de `config/config.go`, `cmd/main.go`, `docker-compose.yaml`, `scripts/terraform/`, `scripts/k8s/`, `Makefile` e da rota pública do Kong

## Cenários de Usuário e Testes *(obrigatório)*

### História de Usuário 1 - Rodar o serviço localmente (Prioridade: P1)

Um desenvolvedor precisa subir o `auth-api` com DynamoDB local e obter um token sem depender do cluster.

**Por que esta prioridade**: é o caminho mais rápido para testar o fluxo de autenticação.

**Teste independente**: `make docker-up`, depois `POST localhost:5003/v1/auth/token` com `demo-client`/`demo-secret`; o seed deve ter gravado os tenants.

**Cenários de aceitação**:

1. **Dado** que `.env` não existe, **Quando** `make docker-up` roda, **Então** `.env.example` é copiado e o Compose sobe LocalStack, `auth-api` e o `seed`.
2. **Dado** o LocalStack pronto, **Quando** o hook `init.sh` executa, **Então** a tabela `AuthTenants` existe com hash key `client_id`.
3. **Dado** o `seed` concluído, **Quando** um token é solicitado em `localhost:5003`, **Então** o serviço responde `200`.

---

### História de Usuário 2 - Implantar no cluster e expor via Kong (Prioridade: P1)

Um operador precisa provisionar a tabela, os segredos e o Deployment, mantendo o acesso HTTP somente pelo gateway.

**Por que esta prioridade**: o `auth-api` é o emissor do token e precisa estar disponível antes das APIs de negócio.

**Teste independente**: `make up` no `infra-local` (ou `make provision` + `make apply` + `make seed`), depois `make token`; o token deve vir do Kong em `:30080`.

**Cenários de aceitação**:

1. **Dado** o LocalStack no cluster, **Quando** `make provision` roda no `infra-local`, **Então** a tabela `AuthTenants` é criada de forma idempotente; **Quando** `make apply` roda no `auth-api`, **Então** o Secret `auth-api-secrets` é criado/atualizado e `scripts/k8s/` é aplicado.
2. **Dado** o Deployment no ar, **Quando** o Kong recebe `POST /v1/auth/token`, **Então** a requisição chega ao Service `auth-api:5003` **sem** exigir JWT e com rate limiting global.
3. **Dado** o Service `auth-api`, **Quando** inspecionado, **Então** é `ClusterIP`; não há NodePort para a aplicação.
4. **Dado** o `JWT_SECRET` vazio no boot, **Quando** o container inicia, **Então** o `main` aborta com `logger.Fatal`.

---

### História de Usuário 3 - Semear tenants de demonstração (Prioridade: P2)

Um operador precisa (re)criar os dois tenants demo de forma repetível.

**Por que esta prioridade**: permite recuperar o ambiente sem recriar a tabela.

**Teste independente**: rodar `make seed` duas vezes e verificar que continuam existindo somente os mesmos dois `client_id`.

**Cenários de aceitação**:

1. **Dado** que a tabela existe, **Quando** `cmd/seed` roda, **Então** `demo-client`/`TN-12345678` e `demo-client-2`/`TN-87654321` são gravados com `active = true` e hash bcrypt.
2. **Dado** que o seed roda novamente, **Quando** termina, **Então** os mesmos itens são sobrescritos (sem duplicatas) e o hash é regenerado.
3. **Dado** que a tabela não existe, **Quando** o seed roda, **Então** ele falha com código de saída diferente de zero.

---

### Casos Limite

- `AUTH_TENANTS_TABLE` e `TOKEN_TTL_SECONDS` têm defaults; `JWT_SECRET` não tem e é obrigatório.
- O `infra-local` cria a tabela com `PAY_PER_REQUEST` via `awslocal`; o Terraform de referência usa `PROVISIONED` 5/5 e o hook do Compose também usa `PAY_PER_REQUEST`. O contrato observável (hash key `client_id`) é o mesmo, mas a capacidade difere.
- O provider Terraform e o `apply.sh` estão fixos em `192.168.67.2:30002` e são referência para AWS real; o fluxo do lab não depende desse IP, pois o `awslocal` roda dentro do pod (`localstack:4566`).
- O Compose desliga o OTel (`OTEL_EXPORTER_OTLP_ENDPOINT=""`); no cluster o endpoint é `otel:4317`.
- O `seed` não está em `scripts/k8s/` (que é aplicado por diretório); ele vive em `scripts/k8s/jobs/` e é disparado por `make seed`.
- O Secret `aws-credentials` é pré-requisito externo; o `auth-api` não o cria.
- A rota pública do Kong aplica `correlation-id` e `rate-limiting` globais, mas não `jwt`/`request-transformer`; o `auth-api` não consome `x-tenant`.

## Requisitos *(obrigatório)*

### Requisitos Funcionais

- **FR-001**: O sistema DEVE ler `APP_PORT` (padrão `5003`), `AUTH_TENANTS_TABLE` (`AuthTenants`), `TOKEN_TTL_SECONDS` (`3600`) e as variáveis AWS via `config.New()` singleton.
- **FR-002**: O sistema DEVE abortar no boot quando `JWT_SECRET` estiver vazio.
- **FR-003**: O `infra-local` DEVE provisionar a tabela `AuthTenants` com hash key `client_id` via `awslocal` no fluxo do lab; o Terraform do `auth-api` permanece como referência para AWS real.
- **FR-004**: O ambiente Compose DEVE criar a mesma tabela via hook `ready.d` do LocalStack.
- **FR-005**: O seed DEVE gravar os dois tenants demo com `client_id`, `org_id`, hash bcrypt, `active` e timestamps RFC3339.
- **FR-006**: O seed DEVE ser repetível sem criar itens duplicados.
- **FR-007**: A imagem DEVE conter os binários `/auth-api` e `/auth-seed`, com entrypoint `/auth-api` e porta `5003`.
- **FR-008**: O Deployment DEVE consumir `auth-api-env`, `auth-api-secrets` e `aws-credentials`, com probes em `/health/live` e `/health/ready`.
- **FR-009**: O Service `auth-api` DEVE ser `ClusterIP` na porta `5003`.
- **FR-010**: O Kong DEVE expor `POST /v1/auth/token` sem o plugin `jwt`, para permitir a emissão do primeiro token.
- **FR-011**: `make secret` DEVE criar/atualizar `auth-api-secrets` a partir de `JWT_SECRET`, sem versionar o valor.
- **FR-012**: `make token` DEVE solicitar o token via Kong (`http://<minikube-ip>:30080/v1/auth/token`).

### Entidades Principais

- **Config**: `AppPort`, `AwsAddress`, `AwsRegion`, `AwsAccessKeyID`, `AwsSecretAccessKey`, `TenantsTable`, `JWTSecret`, `TokenTTL`.
- **AuthTenants**: tabela DynamoDB com `client_id` (hash), `org_id`, `client_secret_hash`, `active`, timestamps.
- **auth-api-env**: ConfigMap com a configuração não secreta.
- **auth-api-secrets**: Secret com `JWT_SECRET` (e segredos demo do seed).
- **aws-credentials**: Secret externo com credenciais AWS/LocalStack.
- **auth-api-seed**: Job one-shot que executa `/auth-seed`.
- **Rota Kong `auth-token`**: path `/v1/auth/token`, service `auth-api:5003`, sem `jwt`.

## Critérios de Sucesso *(obrigatório)*

### Resultados Mensuráveis

- **SC-001**: `make docker-up` sobe o ambiente e o endpoint responde `200` com os tenants demo sem passos manuais de criação de tabela.
- **SC-002**: `make provision` recria a tabela e os demais recursos do lab de forma idempotente, e `make apply` aplica os manifests sem erro.
- **SC-003**: 100% das chamadas de token no cluster passam pelo Kong; não há NodePort da aplicação.
- **SC-004**: Nenhum valor de `JWT_SECRET` aparece no repositório; somente no Secret do cluster e no `.env` local (gitignored).
- **SC-005**: Duas execuções consecutivas do seed mantêm exatamente dois tenants demo.
- **SC-006**: O token obtido via `make token` é aceito pelo Kong nas rotas autenticadas.

## Suposições

- O LocalStack está no ar no cluster (`deployment/localstack`) durante `make provision`; o provisionamento roda dentro do pod e não depende do IP do Minikube.
- O Secret `aws-credentials` já existe no namespace.
- O Kong do `infra-local` está aplicado e possui os consumidores correspondentes aos `org_id` dos tenants.
- O ambiente é local e controlado; as credenciais de demonstração não são reutilizadas fora do lab.
