# Especificação da Funcionalidade: Observabilidade e Arquitetura

**Branch da funcionalidade**: `003-observabilidade-e-arquitetura`

**Criado**: 2026-12-08

**Status**: Rascunho (derivado do código em `0b83c44`)

**Entrada**: engenharia reversa de `internal/adapters/inbound/http/server/server.go`, `cmd/main.go`, `internal/core/auth/ports/ports.go`, `scripts/check-architecture.sh` e dos testes

## Cenários de Usuário e Testes *(obrigatório)*

### História de Usuário 1 - Probes confiáveis no cluster (Prioridade: P1)

Um operador precisa que o Kubernetes saiba quando o pod está vivo e quando pode receber tráfego.

**Por que esta prioridade**: probes incorretas causam reinícios desnecessários ou tráfego para um pod sem DynamoDB.

**Teste independente**: chamar `/health/live` e `/health/ready` com o DynamoDB disponível e indisponível.

**Cenários de aceitação**:

1. **Dado** o processo em execução, **Quando** `/health/live` é chamado, **Então** responde `200` sem consultar dependências.
2. **Dado** o DynamoDB acessível, **Quando** `/health/ready` é chamado, **Então** responde `200`.
3. **Dado** o DynamoDB inacessível, **Quando** `/health/ready` é chamado, **Então** responde `503` em até 500 ms de espera pela dependência.

---

### História de Usuário 2 - Rastrear sem vazar segredo (Prioridade: P1)

Um desenvolvedor precisa correlacionar chamadas e ver traces, sem que o `client_secret` apareça nos logs.

**Por que esta prioridade**: o corpo do endpoint de token contém credencial sensível.

**Teste independente**: inspecionar os logs e traces de uma chamada de token.

**Cenários de aceitação**:

1. **Dado** qualquer request, **Quando** ele é processado, **Então** passa pelos interceptores de tracer, logger e `otelecho` do core-sdk.
2. **Dado** um `POST /v1/auth/token`, **Quando** o logger registra a requisição, **Então** o corpo **não** é logado (`LogRequestBody: false`).
3. **Dado** `OTEL_EXPORTER_OTLP_ENDPOINT` configurado, **Quando** o serviço inicia, **Então** `otel.Start` inicializa a exportação antes da composição.
4. **Dado** SIGINT/SIGTERM, **Quando** o processo encerra, **Então** o servidor faz shutdown gracioso com timeout de 25 s.

---

### História de Usuário 3 - Manter a regra de dependência (Prioridade: P2)

Um mantenedor precisa garantir que o core continue independente de Echo, AWS SDK e configuração.

**Por que esta prioridade**: preserva a testabilidade e a arquitetura hexagonal.

**Teste independente**: `make arch-check` após introduzir um import proibido no core.

**Cenários de aceitação**:

1. **Dado** um import de `adapters`, `config`, AWS SDK, Echo ou `core-sdk/pkg/aws` em `internal/core`, **Quando** `make arch-check` roda, **Então** falha com o arquivo e a linha.
2. **Dado** o core limpo, **Quando** `make arch-check` roda, **Então** termina com sucesso.
3. **Dado** um teste da suíte, **Quando** ele roda, **Então** usa fakes das portas e um tracer noop, sem Docker/AWS.

---

### Casos Limite

- O `auth-api` **não** tem middleware de autenticação/tenant: a validação de JWT é do Kong. O handler de token é público por desenho.
- `Health` usa `DescribeTable`, não `DescribeTable` paginado; a permissão `dynamodb:DescribeTable` é necessária.
- O timeout de readiness (500 ms) é do contexto HTTP, não do cliente AWS.
- `TestMain` instala o tracer noop apenas no pacote `server`; os demais testes não inicializam OTel.
- O composition root constrói todos os adaptadores uma vez; não há recriação por request.
- O logger padrão do core-sdk tem redação de corpo como stub; a proteção real aqui é `LogRequestBody: false`.

## Requisitos *(obrigatório)*

### Requisitos Funcionais

- **FR-001**: O sistema DEVE expor `GET /health/live` retornando `200` sem dependências.
- **FR-002**: O sistema DEVE expor `GET /health/ready` consultando o DynamoDB com timeout de 500 ms e retornando `200`/`503`.
- **FR-003**: O sistema DEVE inicializar o OTel (`otel.Start`) antes de montar os adaptadores.
- **FR-004**: O sistema DEVE encadear os interceptores de tracer, logger e `otelecho` em todas as rotas.
- **FR-005**: O logger DEVE operar com `LogRequestBody: false` e pular `/health/live` e `/health/ready`.
- **FR-006**: O sistema DEVE encerrar com shutdown gracioso de 25 s ao receber SIGINT/SIGTERM.
- **FR-007**: O core (`internal/core/auth/**`) NÃO DEVE importar adapters, `config`, AWS SDK, Echo ou `core-sdk/pkg/aws`.
- **FR-008**: `make arch-check` DEVE falhar quando a regra de dependência for violada.
- **FR-009**: Os adaptadores DEVEM ser construídos uma única vez em `cmd/main.go` e injetados por construtor.
- **FR-010**: A suíte DEVE rodar sem Docker, AWS ou LocalStack, usando fakes das portas.
- **FR-011**: O repositório DynamoDB DEVE implementar `ports.HealthChecker` para a readiness.
- **FR-012**: O `auth-api` NÃO DEVE implementar validação de JWT próprio; a autenticação é responsabilidade do gateway.

### Entidades Principais

- **Server**: Echo com rotas de health e token, `ServeHTTP` para testes, `Start`/`Shutdown`.
- **Portas**: `TokenUseCase`, `TenantRepository`, `TokenIssuer`, `HealthChecker`.
- **Adaptadores**: `dynamodb.Repository` (repo + health), `token.Issuer` (HS256).
- **Composition root**: `cmd/main.go`, único ponto que conhece adaptadores concretos e ambiente.
- **Guarda de arquitetura**: `scripts/check-architecture.sh` com lista de imports proibidos.

## Critérios de Sucesso *(obrigatório)*

### Resultados Mensuráveis

- **SC-001**: `/health/live` responde `200` em 100% das chamadas, mesmo com dependências fora.
- **SC-002**: `/health/ready` responde `503` em até ~500 ms quando o DynamoDB está indisponível.
- **SC-003**: Nenhum `client_secret` aparece em logs gerados pelo interceptor.
- **SC-004**: `make arch-check` passa no estado atual e falha ao introduzir import proibido no core.
- **SC-005**: `go test ./...`, `go build ./...` e `go vet ./...` passam sem serviços externos.
- **SC-006**: 100% dos adaptadores são construídos no composition root, sem singletons globais de infraestrutura.

## Suposições

- O coletor OTel (`otel:4317`) está disponível no cluster; localmente o Compose desliga a exportação.
- O `core-sdk` mantém os interceptores de tracer/logger/`otelecho` com a API usada aqui.
- O Kubernetes usa os caminhos `/health/live` e `/health/ready` nas probes do Deployment.
- O `auth-api` roda atrás do Kong; não há exposição direta de tráfego de negócio.
