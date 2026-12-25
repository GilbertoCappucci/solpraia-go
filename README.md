# solpraia-go

Cliente em **Go** com dois objetivos:

1. **Testar APIs** do [solpraia-rust](../solpraia-rust/) (`/api/v1`).
2. **Simular agentes** de uso real (futuro).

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
| `api test-group <groupId>` | esqueleto |
| `api test-all` | esqueleto |

## Build

```bash
go build -o bin/solpraia ./cmd/solpraia
```