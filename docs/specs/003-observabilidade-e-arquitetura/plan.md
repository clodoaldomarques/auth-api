# Plano de Implementação: Observabilidade e Arquitetura

**Branch**: `003-observabilidade-e-arquitetura` | **Data**: 2026-12-08 | **Spec**: [spec.md](spec.md)

**Entrada**: especificação derivada de `cmd/main.go`, `internal/adapters/inbound/http/server/server.go`, `internal/core/auth/ports/ports.go`, `scripts/check-architecture.sh` e dos `*_test.go`.

**Nota**: decisões já implementadas no código em `0b83c44`.

## Resumo

O serviço segue o mesmo esqueleto hexagonal dos demais repos: `cmd/main.go` compõe adaptadores e caso de uso, o servidor Echo encadeia tracer/logger/`otelecho` e expõe health, e o core depende apenas de portas e domínio. A guarda `arch-check` mantém a regra de dependência; a suíte é unitária e determinística.

## Contexto Técnico

**Linguagem/Versão**: Go 1.27.1

**Dependências principais**: Echo v4.16.0, core-sdk v0.9.0 (otel, tracer, logger, `otelecho`)

**Armazenamento**: DynamoDB usado também como dependência da readiness (`DescribeTable`)

**Testes**: `testify`, fakes de `TokenUseCase`/`TenantRepository`/`TokenIssuer`, `TestMain` com tracer noop no pacote `server`

**Plataforma alvo**: container Kubernetes com probes HTTP

**Tipo de projeto**: serviço HTTP com adaptadores inbound/outbound

**Metas de desempenho**: readiness com timeout de 500 ms; shutdown de 25 s

**Restrições**: sem middleware de autenticação no serviço; autenticação no Kong

**Escopo**: 2 rotas de health, 1 endpoint de negócio, 4 portas, 1 guarda de arquitetura

## Verificação da Constituição

| Princípio | Situação | Evidência |
|---|---|---|
| I. Core sem infraestrutura | Passa | `ports/ports.go` + `make arch-check` |
| II. Credenciais protegidas | Passa | `LogRequestBody: false` em `server.go` |
| III. Contrato com o Kong | Passa | sem middleware de JWT; borda resolve autenticação |
| IV. Configuração singleton | Passa | `otel.Start` + `config.New()` no `main` |
| V. Observabilidade no request | Passa | tracer, logger e `otelecho` encadeados |
| VI. Testes determinísticos | Passa | fakes + tracer noop |
| VII. Infra como código | Passa | probes no Deployment; OTel no ConfigMap |

## Estrutura do Projeto

### Documentação (esta funcionalidade)

```text
docs/specs/003-observabilidade-e-arquitetura/
├── spec.md
├── plan.md
└── tasks.md
```

### Código-fonte (raiz do repositório)

```text
cmd/main.go                                  # otel.Start, composição, signal handling, shutdown
internal/adapters/inbound/http/server/server.go # middlewares, rotas de health, Start/Shutdown/ServeHTTP
internal/adapters/inbound/http/server/server_test.go # liveness, readiness, rotas
internal/core/auth/ports/ports.go            # contratos
internal/core/auth/application/service.go    # caso de uso
internal/adapters/outbound/dynamodb/tenant_repository.go # repositório + Health
internal/adapters/outbound/token/issuer.go   # issuer
scripts/check-architecture.sh                # imports proibidos no core
scripts/k8s/deployment.yaml                  # probes e recursos
```

**Decisão de estrutura**: o repositório DynamoDB implementa tanto `TenantRepository` quanto `HealthChecker`; isso evita um adapter vazio só para readiness. O `Server` recebe o handler e o `HealthChecker` por construtor, então os testes montam o servidor sem infraestrutura.

## Decisões Técnicas

- **Health separado**: liveness sem dependência (não reinicia o pod por indisponibilidade do DynamoDB); readiness com `DescribeTable` e timeout curto (retira o pod do balanceamento quando o banco não responde).
- **Interceptores do core-sdk**: o tracer propaga contexto; o logger é configurado para **não** ler o corpo, porque o endpoint de token recebe `client_secret`; o `otelecho` adiciona spans HTTP.
- **Sem auth no serviço**: o `auth-api` não valida JWT; a rota é pública na borda e as demais APIs são protegidas pelo Kong. Implementar validação aqui duplicaria responsabilidade sem benefício.
- **Composition root único**: `cmd/main.go` instancia repositório, issuer, serviço, handler e servidor, e injeta o repositório como health checker. Nenhum pacote cria cliente AWS por conta própria.
- **Graceful shutdown**: `signal.Notify` para SIGINT/SIGTERM e `http.Server.Shutdown` com 25 s; o processo não encerra requests em andamento abruptamente.
- **Guarda de arquitetura**: `scripts/check-architecture.sh` procura strings de import proibidas em `internal/core`; é barato e roda no CI e no `make arch-check`.
- **Testes determinísticos**: `TestMain` instala tracer noop; fakes implementam as portas; não há dependência de rede.

## Complexidade Conhecida

| Desvio | Por que existe | Alternativa mais simples considerada |
|---|---|---|
| Logger com redação de corpo ainda stub no core-sdk | Dependência externa compartilhada | Desligar o log de corpo no serviço (feito) |
| Sem spans manuais no caso de uso | Escopo pequeno; interceptor HTTP já cobre | Adicionar `span.SetError` no serviço |
| Readiness usa `DescribeTable` | Contrato simples com o repositório | `GetItem` em um item sentinela |
| `arch-check` por `grep` de imports | Simples e suficiente para o tamanho do repo | `go list -deps` com allowlist |
| Testes de health sem DynamoDB real | Determinismo e velocidade | `httptest` com fake do `HealthChecker` (feito) |
| Sem teste do shutdown gracioso | Baixo risco e custo de teste alto | Teste de integração com sinal |
