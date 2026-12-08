# Especificação da Funcionalidade: Emissão de Token

**Branch da funcionalidade**: `001-emissao-de-token`

**Criado**: 2026-12-08

**Status**: Rascunho (derivado do código em `0b83c44`)

**Entrada**: engenharia reversa de `Handler.CreateToken`, `Service.IssueToken`, `token.Issuer` e do contrato com o Kong

## Cenários de Usuário e Testes *(obrigatório)*

### História de Usuário 1 - Trocar credenciais por um token (Prioridade: P1)

Um cliente registrado precisa obter um JWT para chamar as APIs de negócio atrás do Kong.

**Por que esta prioridade**: sem o token não há acesso autenticado a nenhum serviço.

**Teste independente**: com a tabela `AuthTenants` semeada, enviar `POST /v1/auth/token` com `demo-client`/`demo-secret` e verificar `200` com `access_token`, `token_type = Bearer`, `expires_in` e `org_id`.

**Cenários de aceitação**:

1. **Dado** um `client_id` ativo com `org_id` preenchido e o segredo correto, **Quando** o token é solicitado, **Então** o sistema responde `200` com um JWT HS256 e `expires_in` igual a `TOKEN_TTL_SECONDS`.
2. **Dado** o token emitido, **Quando** as claims são decodificadas, **Então** `iss` é o `org_id`, `sub` é o `client_id`, `iat` é o instante da emissão e `exp` é `iat + TTL`.
3. **Dado** que o Kong valida o token, **Quando** o `iss` corresponde a um `jwt_secret` de consumidor, **Então** o gateway injeta `x-tenant` com o `custom_id` desse consumidor.

---

### História de Usuário 2 - Rejeitar credenciais sem revelar detalhes (Prioridade: P1)

Um cliente tenta autenticar com dados errados e não deve descobrir se o `client_id` existe.

**Por que esta prioridade**: evitar enumeração de clientes e vazamento de informação.

**Teste independente**: chamar o endpoint com `client_id` inexistente, com segredo errado e com tenant inativo; comparar status e corpo.

**Cenários de aceitação**:

1. **Dado** um `client_id` inexistente, **Quando** o token é solicitado, **Então** o sistema responde `401` com `ERR0003` e a mensagem `invalid credentials`.
2. **Dado** um tenant com `active = false`, **Quando** o token é solicitado com o segredo correto, **Então** o sistema responde `401 ERR0003`.
3. **Dado** um tenant ativo com `org_id` vazio, **Quando** o token é solicitado, **Então** o sistema responde `401 ERR0003`.
4. **Dado** um segredo diferente do hash armazenado, **Quando** o token é solicitado, **Então** o sistema responde `401 ERR0003`.

---

### História de Usuário 3 - Validar a requisição (Prioridade: P2)

Um cliente envia corpo inválido e recebe um erro que identifica o problema de formato, sem detalhes de credencial.

**Por que esta prioridade**: manter o contrato previsível para clientes e ferramentas.

**Teste independente**: enviar JSON malformado, campos ausentes e `client_id` em branco.

**Cenários de aceitação**:

1. **Dado** um corpo que não é JSON válido, **Quando** o endpoint é chamado, **Então** o sistema responde `400 ERR0001` com `invalid request body`.
2. **Dado** um corpo sem `client_id` ou sem `client_secret`, **Quando** o endpoint é chamado, **Então** o sistema responde `400 ERR0002` com `client_id and client_secret are required`.
3. **Dado** um `client_id` contendo apenas espaços, **Quando** o endpoint é chamado, **Então** o valor é normalizado com `TrimSpace` e a ausência é tratada como `ERR0002`.

---

### Casos Limite

- O `client_id` é normalizado com `TrimSpace` no handler e novamente no caso de uso; o `client_secret` **não** é normalizado.
- O lookup usa `ConsistentRead`, então uma escrita recém-concluída é visível imediatamente.
- Erro de infraestrutura no repositório (que não seja `ErrTenantNotFound`) e erro de assinatura no issuer retornam `500 ERR0004`, não `401`.
- O JWT é assinado com um segredo HS256 compartilhado; não há validação de `aud`, emissão de refresh token ou revogação.
- `iss = org_id` é simultaneamente a key do `jwt_secret` do consumidor Kong e o valor injetado em `x-tenant`; mudar o `org_id` de um tenant exige atualizar o consumidor no Kong.
- `expires_in` é o TTL configurado; não é recalculado a partir de `exp`.

## Requisitos *(obrigatório)*

### Requisitos Funcionais

- **FR-001**: O sistema DEVE expor `POST /v1/auth/token` recebendo JSON com `client_id` e `client_secret`.
- **FR-002**: O sistema DEVE normalizar `client_id` com `TrimSpace` e rejeitar campo vazio ou ausente com `400 ERR0002`.
- **FR-003**: O sistema DEVE rejeitar corpo inválido com `400 ERR0001`.
- **FR-004**: O sistema DEVE buscar o tenant por `client_id` com leitura consistente.
- **FR-005**: O sistema DEVE tratar tenant inexistente como credencial inválida (`401 ERR0003`).
- **FR-006**: O sistema DEVE rejeitar tenant inativo ou com `org_id` vazio como credencial inválida (`401 ERR0003`).
- **FR-007**: O sistema DEVE comparar o segredo com `client_secret_hash` usando bcrypt e tratar divergência como `401 ERR0003`.
- **FR-008**: O sistema DEVE assinar um JWT HS256 com `iss = org_id`, `sub = client_id`, `iat` e `exp = iat + TTL`.
- **FR-009**: O sistema DEVE responder `200` no formato OAuth2: `access_token`, `token_type = Bearer`, `expires_in` e `org_id`.
- **FR-010**: O sistema DEVE mapear falhas internas (repositório ou issuer) para `500 ERR0004`, sem detalhes internos.
- **FR-011**: O sistema NÃO DEVE persistir ou registrar o segredo em texto claro.
- **FR-012**: O sistema NÃO DEVE distinguir, na resposta, cliente inexistente de segredo errado ou tenant inativo.

### Entidades Principais

- **Tenant**: `client_id`, `org_id`, `secret_hash`, `active`, `created_at`, `updated_at`; `Usable()` exige `active` e `org_id` preenchido.
- **tokenRequest**: DTO de entrada com `client_id` e `client_secret`.
- **TokenResult / TokenResponse**: resultado do caso de uso no formato OAuth2.
- **IssuedToken**: valor assinado e `expires_in` em segundos.
- **JWT**: claims `iss`, `sub`, `iat`, `exp` assinadas com HS256.

## Critérios de Sucesso *(obrigatório)*

### Resultados Mensuráveis

- **SC-001**: 100% das requisições com credenciais válidas recebem `200` e um JWT verificável com o `JWT_SECRET`.
- **SC-002**: 100% das claims emitidas seguem `iss = org_id` e `sub = client_id`.
- **SC-003**: 100% das falhas de credencial retornam exatamente `401 ERR0003`, sem variação de mensagem.
- **SC-004**: Nenhum segredo em texto claro aparece no DynamoDB, nos logs ou em respostas.
- **SC-005**: A suíte unitária (`go test ./...`) cobre sucesso, campos ausentes, JSON inválido, credencial inválida, erro de repositório, erro do issuer e verificação de assinatura.

## Suposições

- A tabela `AuthTenants` existe e foi semeada com os tenants de demonstração.
- `JWT_SECRET` está configurado e é o mesmo cadastrado nos consumidores do Kong.
- O Kong é o único ingress autenticado; o `auth-api` confia que chamadas diretas ao Service são de debug local.
- O relógio do host está razoavelmente sincronizado com o do Kong para a validação de `exp`.
