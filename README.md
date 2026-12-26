# solpraia-go

Cliente em **Go** com dois objetivos:

1. **Testar APIs** do [solpraia-rust](../solpraia-rust/) (`/api/v1`) — `api test`, `api test-group`.
2. **Simular humanos** — gera + executa no mesmo comando — `simulate run` (ver [catalog/simulator/README.md](catalog/simulator/README.md)).
3. **Simular uso** do funil (orchestrator + commands) — `api funnel` / `api funnel -auto`.

## Catálogo de contrato (solpraia-rust)

O índice de operações vem de **`docs/api/catalog.md`**, gerado no Rust:

```bash
# no solpraia-rust
npm run api:catalog

# copie para cá (exemplo)
cp ../solpraia-rust/docs/api/catalog.md docs/api/catalog.md
```

Não edite `catalog.md` à mão neste repo.

## Catálogo de uso (este repo)

Parâmetros, corpos e status esperados ficam em **`catalog/usage.json`**.  
Placeholders `${EMAIL}`, `${PASSWORD}`, `${token}`, etc. são preenchidos **no comando** (não há usuário fixo no repo).

Grupos para `test-group` / `test-all`: **`catalog/groups.json`**.

Mapa cliente `next_action` → `operationId` (sem regra de negócio): **`catalog/funnel.json`**.

## Simulador (um comando: seed + execução)

```bash
go run ./cmd/solpraia simulate run -n 30 -verbose
# só spawn (sem HTTP):
go run ./cmd/solpraia simulate run -n 5 -dry-run
```

Cada execução **gera na hora** admin1…adminN (modo indexed) + personalidade; depois register → funnel. `-seed` opcional só para repetir jitter. Ver `catalog/simulator/`.

## Configuração

```bash
cp .env.example .env
# só SOLPRAIA_BASE_URL e opcionalmente SOLPRAIA_BEARER_TOKEN
```

## Testar uma API (individual)

```bash
go run ./cmd/solpraia api test getApiVersion
go run ./cmd/solpraia api test issueAuthToken \
  -email seu@email.com -password 'suasenha' -verbose
go run ./cmd/solpraia api test confirmPlanPayment \
  -email seu@email.com -password 'suasenha' \
  -var plan_payment_id=1

# orchestrator cold start
go run ./cmd/solpraia api test resolveAuthBootstrap

# funil: anonymous → login (cookie) → bootstrap de novo
go run ./cmd/solpraia api test-group auth-funnel \
  -email seu@email.com -password 'suasenha' -verbose

# orchestrator: onde o Rust quer que você vá + quais APIs chamar
go run ./cmd/solpraia api funnel

# simular: login automático; OTP via data.debug_code (resend + reveal no Rust dev)
go run ./cmd/solpraia api funnel -auto \
  -email seu@email.com -password 'suasenha' -verbose
# 2FA TOTP: -var code=123456 (não vem de debug_code)
  # Bearer: copie access_token da resposta de issueAuthToken:
  #   -bearer '…'   ou SOLPRAIA_BEARER_TOKEN no .env

# listar APIs com exemplos de path/query/body (catalog/usage.json)
go run ./cmd/solpraia api list
```

Saída `OK` / `FALHA` com HTTP esperado vs obtido. Exit code `1` em falha.

### Flags do `api test`

| Flag | Uso |
| --- | --- |
| `-email` / `-password` | Preenchem `${EMAIL}` e `${PASSWORD}` no body/query |
| `-bearer` | Header `Authorization` (alternativa a `SOLPRAIA_BEARER_TOKEN`) |
| `-var chave=valor` | Qualquer `${chave}` no `usage.json` (repetível) |
| `-body` | Corpo JSON inline ou `@payload.json` (substitui o body do `usage.json`; ainda expande `${…}`) |
| `-request` | JSON com `path`, `query`, `body`, `expect_status`, `headers` (mescla no `usage.json`) |
| `-base-url` | Sobrescreve `SOLPRAIA_BASE_URL` |

Exemplo só com JSON no comando:

```bash
go run ./cmd/solpraia api test issueAuthToken -body '{
  "email": "platform@solpraia.com.br",
  "password": "45rtfgvb",
  "device_name": "solpraia-go"
}'

go run ./cmd/solpraia api test issueAuthToken -body @./my-token-request.json
```

### Próximos modos

| Comando | Estado |
| --- | --- |
| `api test <operationId>` | **ativo** |
| `api test-group <groupId>` | **ativo** (sequência + cookie jar) |
| `api test-all` | **ativo** (todos os grupos em `groups.json`) |
| `api funnel` | **ativo** (bootstrap + sugestões; `-auto` simula passos) |

## Build

```bash
go build -o bin/solpraia ./cmd/solpraia
```