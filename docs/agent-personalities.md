# Agentes e personalidades

O simulador não modela apenas “N threads batendo na API”. O **modelo de jornada** (landing, sorteios, hierarquia de rotas, plano no spawn) está em **[behavior-model.md](behavior-model.md)**. Cada **agente** é um ator sintético com **papel no produto**, **estado de sessão** e **personalidade** (como ele usa o tempo e o ritmo das chamadas). Isso separa **cenário** (roteiro HTTP / `operationId`) de **quem** executa e **como** executa.

## Terminologia

| Termo | Significado |
| --- | --- |
| **Agente** | Goroutine de longa duração + cliente HTTP + estado (cookies, token, sale location, carrinho guest, etc.) |
| **VU** (legado no código) | Sinônimo temporário de agente anônimo na fase 1; tende a virar `internal/agent` |
| **Personalidade** | Parâmetros de comportamento do agente (tempos, rampa, variância, tolerância a erro) |
| **Arquétipo / papel** | **`admin`**, **`staff`**, **`customer`**, **`guest`** (não logado) — define roteiros e se há sessão |
| **Cenário** | Script de passos HTTP compartilhável; vários arquétipos podem rodar o mesmo ou cenários diferentes numa **mistura** futura |

## Intenção de produto

1. **Realismo operacional** — Na praia, um garçom (staff) alterna menu e comanda com pausas curtas; um guest no guarda-sol navega o cardápio devagar; o admin abre relatório com menos frequência mas consultas mais pesadas.
2. **Carga heterogênea** — Picos não são todos iguais: mistura de leitura/escrita, sessões longas vs logins rápidos, vários `sale_location_id`.
3. **Evolução sem reescrever** — Novos papéis entram como novo `Role` + factory de personalidade + cenários; o motor (loop, métricas, `.env`) permanece.
4. **Paridade API-first** — Agentes consomem só `/api/v1` documentado no [solpraia-rust](../solpraia-rust/docs/openapi-v1.yaml); staff/admin com contexto de estabelecimento quando a API exigir (`X-Sale-Location-Id`, sessão ou Bearer).

## Personalidade (propriedades)

Propriedades planejadas. **Negrito** = prioridade para as próximas fases.

| Propriedade | Descrição | Fase |
| --- | --- | --- |
| **`Role`** | `admin`, `staff`, `customer`, `guest` | `config/agents.json` |
| **`ThinkTime`** | Pausa entre iterações do roteiro (`min`/`max` ou distribuição) | 1 (global), **2** (por agente) |
| **`StartDelay` (rampa)** | Atraso antes do primeiro request — evita que todos os agentes batam juntos no “início” | **2** |
| **`Pace`** | Multiplicador >0 nos tempos (1.0 = normal; 0.5 = mais rápido; 2.0 = mais lento) | 2 |
| **`ThinkJitter`** | Variância extra por agente (seed derivada do `ID`) | 2 |
| `SessionMode` | `cookie` (Inertia/web) vs `bearer` (mobile / `issueAuthToken`) | 2 |
| `RampUpWindow` | Distribuir `StartDelay` uniformemente em uma janela (ex. 5s) | 3 |
| `Burstiness` | Ocasionais rajadas (vários passos sem pausa) | 4+ |
| `RetryPolicy` | O que fazer em `429` / 5xx (backoff, abortar agente) | 3 |
| `SaleLocationID` | Contexto fixo ou sorteado de um pool | PDV |

A **velocidade no início** é sobretudo **`StartDelay` + `RampUpWindow`**: agente 1 começa em 0 ms, agente 2 em 200 ms, … ou sorteio dentro de `[0, rampUp]`, cada um com seu `Pace` e `ThinkTime` derivados do arquétipo.

### Exemplo conceitual (futuro)

| Arquétipo | Think típico | StartDelay | Pace | Cenário |
| --- | --- | --- | --- | --- |
| **Staff PDV** | 0,5–3 s | 0–2 s espalhado | 0,9–1,1 | login → `getAuthMe` → menu/checkout |
| **Guest QR** | 2–15 s | 0–10 s | 1,0–1,5 | hub guest → menu (sem login) |
| **Admin** | 5–30 s | 0–5 s | 1,2–1,8 | login → relatórios / dashboard API |
| **Guest (não logado)** | 0–100 ms | 0 | 1,0 | smoke / API pública |

## Arquivo `config/agents.json`

Comportamento (papel, `pace`, colisão de cadastro, prefixos adminN) é editável em **[config/agents.json](../config/agents.json)** — veja **[config/agents.md](../config/agents.md)**. O `.env` continua para URL, VUs, cenário e `SOLPRAIA_OTP_LOG_PATH`.

## Contas sintéticas adminN (fase 2)

Cada agente `ID = n` é um **dono** independente:

| Campo | Regra |
| --- | --- |
| E-mail | `admin{n}@{SOLPRAIA_AGENT_EMAIL_DOMAIN}` (default `solpraia.com.br`) |
| Senha | `SOLPRAIA_AGENT_PASSWORD` (default `45rtfgvb`, igual ao seed `admin1` no Rust) |
| Nome | `Admin{n}` |
| Telefone | Série customizada, depois `+55` na API — ver `internal/agent/identity.go` |

**Telefones (celular BR válido, E.164 `+55` + 11 dígitos nacionais):**

- Padrão: DDD **11**, nono dígito **9**, sufixo **8 dígitos** = índice do agente (`119` + `zero_pad(n, 8)`).
- `admin1` → `+5511900000001`, `admin2` → `+5511900000002`, … até `admin99_999_999`.
- Série antiga (concatenação em `11123456789`) gerava números longos demais e `422` de validação no Rust — **não** reutilizar.

Contas criadas com a série antiga no Postgres precisam de `migrate:fresh` ou cadastro manual com o telefone novo antes de load tests amplos.

**Fluxo por agente (cenários `auth_session` / `auth_bearer`):**

1. `POST registerAccount` — se e-mail/telefone já existir, `loginWithPassword`.
2. Portões de verificação **completos** (`verifyEmail`, `verifyPhone`, OTP pós-login se a plataforma exigir).
3. Loop: `getAuthMe` com **cookie** (`auth_session`) ou **Bearer** após `issueAuthToken` (`auth_bearer`).

**OTP em dev:** códigos de 6 dígitos saem na fila com `MAIL_MAILER=log` / SMS debug. Configure `SOLPRAIA_OTP_LOG_PATH` apontando para o arquivo do `tee` do `npm run dev` (ex. `solpraia-rust/storage/logs/dev-combined.log`). O simulador lê **só bytes novos** após cada `resend` e correlaciona pelo **e-mail** (`Mail logged` / `to=adminN@…`) ou **telefone** (`SMS logged` / `to=+55…`), para vários agentes no mesmo arquivo.

**Limite de cadastro:** no Rust, `registration_limit` default é **5** linhas em `admins` (`src/config/auth/registration.rs`) — inclui o operador de plataforma se o seed criou `Admin` para ele. Com **10 VUs** de cadastro novo, suba o limite (ex. **15**) no dev ou espere **`403`** no register e login só para quem já existir no banco.

**Binário:** após mudanças no simulador, rode `make build` e execute `./bin/solpraia-load` (não um binário antigo no PATH). Fail-fast em linha `ALERT … (esperado HTTP …)` indica build velho.

**Banco:** antes de carga com a nova série de telefones, apague `admin*@solpraia.com.br` órfãos ou `migrate:fresh` no Rust — contas da série antiga geram `422` de e-mail em uso e login com senha que não bate.

### Colisões aleatórias no cadastro (`registry` + `PlanRegister`)

Com `SOLPRAIA_REGISTER_COLLISION_RATE` (default **0.15**, 0–1), cada tentativa de `registerAccount` pode:

- Enviar os dados **corretos** do agente (`admin{n}`), ou
- **De propósito** reutilizar o **e-mail** ou o **telefone** de outro agente **já conhecido como cadastrado** nesta execução (`internal/registry`).

Regras:

1. Só colide com contas que o simulador **já marcou** no registry (register/login com sucesso) — evita “duplicate” em e-mail que ainda não existe no banco.
2. `422` **esperado** (colisão intencional) → **não** faz login; **reinicia o ciclo** com payload válido do próprio agente.
3. `422` porque **a própria** conta já existe → `loginWithPassword` e segue verificação.
4. Outro `422` (validação inesperada) → novo ciclo com dados corretos (até `MaxRegisterAttempts`).

Isso exercita validação de unicidade sem travar o agente: o simulador sempre sabe como voltar ao cadastro “limpo” do `admin{n}`.

## Arquétipos SolPraia (roadmap)

| Papel | Auth | Notas |
| --- | --- | --- |
| **`admin`** | `registerAccount` / `loginWithPassword` + sessão ou Bearer | Dono; `admin1@…` no simulador |
| **`staff`** | Login (+ convite futuro) | Operação barraca; `X-Sale-Location-Id` quando exigido |
| **`customer`** | Login/cadastro cliente (futuro) | Conta de praia / pendura |
| **`guest`** | **Nenhuma** (não logado) | QR público `m/{token}` quando API existir; sem cookie |

O app **solpraia-print** não é agente HTTP de carga neste repo (poll de impressão é outro perfil, se um dia simularmos).

## O que já temos (fase 1)

Implementação atual em `internal/vu`:

- **N agentes clones** — mesmo `ThinkMin`/`ThinkMax` global (`.env` / flags).
- **RNG por `vuID`** — só para sortear pausa; ainda não há `Pace` nem `StartDelay`.
- **Arranque simultâneo** — todos começam no mesmo instante (picos artificiais no t=0).
- **Sem estado** — sem login, cookies persistentes nem Bearer.
- **Cenário único** por execução — smoke / `getApiVersion`.

Isso é suficiente para validar conectividade e métricas; **não** expressa personalidade nem papéis.

## Contrato em código (fase 2)

Pacote [`internal/agent`](../internal/agent/personality.go):

- Tipos `Role`, `Personality`, `ThinkProfile`.
- `SpawnPersonalities(n, archetype, defaults)` — gera N personalidades distintas a partir de defaults (rampa + jitter).

O executor (`vu` → `agent`) passará a:

1. Criar o pool de personalidades no início do teste.
2. `Sleep(StartDelay)` antes do loop.
3. Usar `ThinkTime` efetivo = f(profile, `Pace`, RNG do agente).
4. Anexar sessão conforme `Role` (fase 2: staff com login).

## Cenários vs agentes

- **Fase 2 (auth):** um cenário `auth_me` + arquétipo default `staff` (ou `admin`) com credenciais no `.env`.
- **Futuro:** flag ou JSON `mix: [{ role: staff, vus: 80 }, { role: guest, vus: 200 }]` cada um com cenário ligado ao papel.

## Métricas

Manter agregado global e, quando útil, **por `Role` e `operationId`** (labels no relatório / Prometheus futuro) para ver se guest e staff saturam endpoints diferentes.

## Fase 2 — implementado

- Cenários **`auth_session`** e **`auth_bearer`** (builtin ou `scenarios/*.json`).
- Cadastro/login **adminN**, verificação e-mail/telefone (+ login phone OTP quando redirecionar).
- Personalidade: `SpawnPersonalities` + rampa (`SOLPRAIA_RAMP_SPREAD`).
- 2FA TOTP: erro explícito (contas novas não habilitam 2FA no cadastro).

Próximo: mix de papéis, guest, métricas por `Role`, RPS global.