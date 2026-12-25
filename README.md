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
Valores podem usar `${NOME_VAR}` (lidos de `.env` ou do ambiente).

Grupos para `test-group` / `test-all`: **`catalog/groups.json`**.

## Configuração

```bash
cp .env.example .env
# SOLPRAIA_BASE_URL, PLATFORM_OPERATOR_EMAIL/PASSWORD, SOLPRAIA_BEARER_TOKEN opcional
```

## Testar uma API (individual)

```bash
go run ./cmd/solpraia api test getApiVersion
go run ./cmd/solpraia api test issueAuthToken -verbose

# listar operationIds e se já há entrada em usage.json
go run ./cmd/solpraia api list
```

Saída `OK` / `FALHA` com HTTP esperado vs obtido. Exit code `1` em falha.

### Autenticação

Operações que exigem Bearer/sessão precisam de `SOLPRAIA_BEARER_TOKEN` ou `bearer_token` no bloco da operação em `usage.json`. Obtenha o token com `issueAuthToken` e exporte no `.env`.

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