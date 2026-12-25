# SolPraia Go — simulador de uso e carga

Ferramenta em **Go** para simular **muitos usuários virtuais** acessando e operando o backend **[solpraia-rust](../solpraia-rust/)** como clientes reais fariam: autenticação, navegação, leituras e mutações via **`/api/v1`**.

Este repositório **não** é o servidor do produto nem um app mobile. É um **cliente sintético** para desenvolvimento, regressão de performance e planejamento de escala — complementar aos testes HTTP do Rust (`cargo test`) e ao modelo de carga descrito no legado PHP ([`solpraia/docs/cqrs-read-architecture.md`](../solpraia/docs/cqrs-read-architecture.md)).

## Por que existe

O **solpraia-rust** segue política **API-first**: toda regra de negócio passa por endpoints documentados em OpenAPI ([`solpraia-rust/docs/openapi-v1.yaml`](../solpraia-rust/docs/openapi-v1.yaml)). Um simulador em Go permite:

| Objetivo | O que medimos / validamos |
| --- | --- |
| **Carga** | Taxa de requests/s, latência (p50/p95/p99), erros por `operationId`, saturação de fila/DB no alvo |
| **Uso realista** | Mix de leitura/escrita, think time, sessões longas, vários estabelecimentos (`X-Sale-Location-Id` quando existir) |
| **Contrato** | Respostas JSON, códigos HTTP e limites (`429`, `422`) sob concorrência — antes de ir para produção ou CI de performance |
| **Capacidade** | Comparar resultados com marcos do produto (ex.: horizonte **~1 000 admins × 50 sale points**, picos de leitura/escrita no doc de CQRS) |

Go é adequado aqui por **goroutines leves**, controle fino de taxa (RPS), timeouts e métricas exportáveis (Prometheus, JSON, stdout).

**Fail-fast:** o primeiro **`FALHA`** (rede indisponível, OTP/verificação, bootstrap, cenário quebrado) cancela o contexto e **para todos os VUs**. **`ALERT`** = resposta HTTP diferente do status planejado — o agente **replaneja** (ex. cadastro `422` já existe → login; login inesperado → cadastro), **sem** derrubar os outros. Ver [docs/behavior-model.md](docs/behavior-model.md#erro-fatal-vs-alert).

## O que o simulador **é** e **não é**

| É | Não é |
| --- | --- |
| Cliente HTTP(s) contra o **solpraia-rust** em dev/staging | Substituto do **solpraia** (PHP) em produção |
| Cenários configuráveis (YAML/JSON + flags) | Gerador de tráfego só com `ab`/`wrk` em uma URL |
| Pool de **N usuários** com estado (token, cookies, sale location) | Teste unitário do domínio (fica no repo Rust) |
| Fonte de métricas para tuning T0/T1+ | Impressora (**[solpraia-print](../solpraia-print/)**) |

## Relação com o workspace

Abra o workspace multi-root quando for trabalhar nos três juntos:

**`~/projects/solpraia.code-workspace`** (adicione `solpraia-go` ao array `folders` se ainda não estiver).

| Repositório | Papel |
| --- | --- |
| **[solpraia-rust](../solpraia-rust/)** | **Alvo** do tráfego — HTTP em dev tipicamente **`:8002`**, API **`/api/v1`** |
| **[solpraia](../solpraia/)** | Referência de domínio, UX e modelo de carga (CQRS, read store) |
| **solpraia-go** (este) | Simulador / load generator |
| **[solpraia-print](../solpraia-print/)** | Fora do escopo inicial do simulador (API print no PHP até migrar) |

**Contrato canônico do alvo:** [`solpraia-rust/docs/api/README.md`](../solpraia-rust/docs/api/README.md) · guia consumidor [`for-consumers.md`](../solpraia-rust/docs/api/for-consumers.md).

## Conceitos

### Agentes e personalidades

Cada **agente** é um ator sintético com **papel** **`admin`**, **`staff`**, **`customer`** ou **`guest`** (não logado) e **personalidade**: tempos entre requests, **rampa no início** (`StartDelay`), ritmo (`Pace`), etc. O **cenário** define *o quê* chamar na API; a personalidade define *como* e *quando*.

Documentação: **[docs/agent-personalities.md](docs/agent-personalities.md)** (papéis, cadastro) · **[docs/behavior-model.md](docs/behavior-model.md)** (jornada real: landing → decisões → API).

**Hoje (fase 1):** o pacote `internal/vu` trata todos os agentes como clones anônimos — mesmo think time global, arranque simultâneo, sem login. O pacote `internal/agent` já define tipos e `SpawnPersonalities` para a fase 2.

**Futuro:** mistura de arquétipos (muitos guests + poucos staffs), métricas por papel, roteiros alinhados ao catálogo `/api/v1`.

### Cenário

Descrição declarativa do comportamento, por exemplo:

- **Smoke** — `GET /api/v1/version`, `GET /api/v1/auth/me` com poucos VUs.
- **Auth churn** — login/logout/token em alta concorrência.
- **Operação PDV** (futuro) — mix de catálogo, carrinho, checkout, dashboard — conforme endpoints forem `live` no Rust.

Cada passo referencia um **`operationId`** (OpenAPI) ou método + path, corpo e headers esperados.

### Execução

**Agentes:** [`config/agents.json`](config/agents.md) (copie de `config/agents.example.json`) — papel, personalidade, cadastro, identidade adminN. Detalhes em **[config/agents.md](config/agents.md)**.

**Ambiente `.env`** (veja [`.env.example`](.env.example)) — alvo, cenário, VUs, OTP log. Variáveis com prefixo `SOLPRAIA_`:

| Variável | Exemplo | Descrição |
| --- | --- | --- |
| `SOLPRAIA_BASE_URL` | `https://www.solpraia.com.br` | Origem HTTP(S) do backend, sem `/` final |
| `SOLPRAIA_SCENARIO` | `smoke` | Builtin ou caminho `scenarios/*.json` |
| `SOLPRAIA_VUS` | `10` | Usuários virtuais |
| `SOLPRAIA_DURATION` | `30s` | Duração do teste (`time.ParseDuration`) |
| `SOLPRAIA_THINK_MIN` / `SOLPRAIA_THINK_MAX` | `0s` / `200ms` | Pausa entre iterações por VU |
| `SOLPRAIA_HTTP_TIMEOUT` | `30s` | Timeout por request |
| `SOLPRAIA_AGENT_PASSWORD` | `45rtfgvb` | Senha de todos os adminN |
| `SOLPRAIA_AGENT_EMAIL_DOMAIN` | `solpraia.com.br` | Domínio dos e-mails |
| `SOLPRAIA_OTP_LOG_PATH` | — | **Obrigatório** em cenários auth — log com OTP |
| `SOLPRAIA_RAMP_SPREAD` | `3s` | Espalha `StartDelay` por agente |
| `SOLPRAIA_REGISTER_COLLISION_RATE` | `0.15` | Chance de register com e-mail/telefone duplicado (teste 422) |

Precedência: **shell** (já exportado) → **`.env`** → padrões → **flags CLI** (`--base-url`, `--vus`, …). Outro arquivo: `export SOLPRAIA_ENV_FILE=/path/.env` ou `--env-file /path/.env` nos argumentos.

Parâmetros CLI (futuro: `--rps`, `--output`):

- `--base-url`, `--scenario`, `--vus`, `--duration`, `--think-min`, `--think-max`, `--timeout`
- `--agents-config`, `--behavior-config` (jornada `journey_guest`; catálogo em [config/behavior-profiles.md](config/behavior-profiles.md))

**Pré-requisito:** instância do **solpraia-rust** rodando (`npm run dev` ou `cargo run -- serve` no repo Rust), banco e Redis conforme o ambiente alvo. O simulador **não** sobe infraestrutura.

## Arquitetura planejada (repo vazio → evolução)

```
solpraia-go/
├── cmd/solpraia-load/     # CLI principal
├── internal/
│   ├── client/            # HTTP: cookies, Bearer, CSRF, headers de tenant
│   ├── agent/             # Papéis, personalidade, rampa (SpawnPersonalities)
│   ├── scenario/          # Parser e executor de roteiros
│   ├── vu/                # Executor do pool (evolui para agent)
│   └── metrics/           # Histogramas, contadores, relatório final
├── docs/
│   └── agent-personalities.md
├── scenarios/             # Cenários versionados (smoke, auth, …)
└── README.md
```

Fases sugeridas:

1. **Bootstrap** — módulo Go, CLI mínima, `GET /api/v1/version`, relatório de latência.
2. **Auth** — agentes **staff** com personalidade (rampa + think por agente); login com cookie → `getAuthMe`; Bearer opcional.
3. **Think time + RPS** — distribuições configuráveis, limites e cancelamento graceful.
4. **Cenários PDV/gestão** — alinhados ao catálogo `live` em `solpraia-rust/docs/api/README.md`.
5. **CI opcional** — job que falha se p95 ou taxa de erro ultrapassar limiar (ambiente dedicado).

## Segurança e dados

- Rode **somente** contra **dev/staging** com dados descartáveis (mesmo PostgreSQL `solpraia_rust` do [solpraia-rust](../solpraia-rust/docs/config.md)). O load é só HTTP — migrate/seed ficam no Rust.
- Não commitar senhas reais: usar variáveis de ambiente ou arquivo local ignorado pelo Git (`.env`, `secrets.yaml`).
- Respeitar `throttle` e políticas do servidor alvo; o simulador deve permitir reduzir VUs/RPS ao receber `429`.

## Estado atual

**Fase guest** — `journey_guest`: landing real, decisões (`config/behavior.json`), **status HTTP esperado** + `ALERT` no stderr se a API divergir. **Fase 1–2** — smoke; **auth** admin1…adminN (cadastro, OTP via log, `getAuthMe`); cenários **`auth_session`** (cookie) e **`auth_bearer`** (`issueAuthToken`). Ver [docs/agent-personalities.md](docs/agent-personalities.md).

```bash
cd solpraia-go
cp .env.example .env   # se ainda não tiver .env
go build -o bin/solpraia-load ./cmd/solpraia-load

# usa SOLPRAIA_* do .env (dev :8002 por padrão)
./bin/solpraia-load

# VPS: em .env → SOLPRAIA_BASE_URL=https://www.solpraia.com.br
# ou override pontual:
./bin/solpraia-load --vus 2 --duration 30s
```

Próximo: **fase 2 (auth)** — ver [docs/agent-personalities.md](docs/agent-personalities.md).

## Referências

- [Política API-first (solpraia-rust)](../solpraia-rust/docs/api-first-policy.md)
- [Catálogo API v1](../solpraia-rust/docs/api/README.md)
- [OpenAPI v1](../solpraia-rust/docs/openapi-v1.yaml)
- [Modelo de carga e trilha T0–T5](../solpraia/docs/cqrs-read-architecture.md)
- [AGENTS.md do solpraia-rust](../solpraia-rust/AGENTS.md) — portas dev, `npm run dev`, bancos
- [Agentes e personalidades](docs/agent-personalities.md) — arquétipos e roadmap do simulador

## Licença

A definir junto aos demais repositórios SolPraia.