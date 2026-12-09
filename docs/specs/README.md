# Especificações do Auth API

Bundle derivado por **engenharia reversa** do código em `main` (commit `0b83c44`, 2026-12-08). O `auth-api` é o emissor de tokens do workspace: troca credenciais de cliente por um JWT HS256 que o Kong valida na borda.

## Estrutura

| Arquivo | Conteúdo |
|---|---|
| `constitution.md` | Princípios e restrições extraídos da forma como o projeto é implementado |
| `platform.md` | Contexto técnico: stack, configuração, DynamoDB, infra local, deploy e testes |
| `001-emissao-de-token/` | Troca de `client_id`/`client_secret` por JWT e contrato de claims com o Kong |
| `002-configuracao-e-infraestrutura/` | Configuração, tabela `AuthTenants`, seed, Compose, manifests k8s e Terraform de referência |
| `003-observabilidade-e-arquitetura/` | Health, tracing, logging, porta/adapters e a guarda `arch-check` |
| [`api/openapi.yaml`](../../api/openapi.yaml) | Contrato HTTP legível por máquina: `/v1/auth/token` e health |

Cada funcionalidade segue o formato Spec Kit:

- `spec.md` — cenários de usuário, requisitos funcionais (FR), entidades e critérios de sucesso (SC).
- `plan.md` — decisões técnicas, estrutura de arquivos e complexidade conhecida.
- `tasks.md` — sequência de implementação/reconstrução; `[x]` indica tarefa concluída no código.

## Convenção das tarefas

- `[x]` = comportamento **implementado** (no commit de referência ou em mudança posterior, como o provisionamento centralizado no `infra-local`).
- `[ ]` = lacuna ou melhoria identificada (bug conhecido, teste ausente, trabalho diferido).

Os identificadores `US`, `FR`, `SC` e `T` seguem a nomenclatura do Spec Kit para permitir rastreabilidade entre spec, plano e tarefas.

## Uso para estudo

1. Leia `constitution.md` e `platform.md`.
2. Escolha uma funcionalidade e leia `spec.md` antes de olhar o código.
3. Compare `plan.md` com os arquivos citados.
4. Use `tasks.md` para identificar o que foi implementado e o que ficou como exercício.

As specs devem acompanhar o código: se um caminho, porta, claim ou comportamento mudar, atualize também estes arquivos e a constituição.
