# Modelo de comportamento — usuário real (não só RPS)

Este documento descreve **o que o solpraia-go deve simular** além de “N goroutines em loop”: um **usuário com intenção**, limitado pelo **que a aplicação permite**, tomando **decisões aleatórias** em cada passo — sempre executando **HTTP/API reais** no [solpraia-rust](../../solpraia-rust/).

**Estado da implementação:** cenário **`journey_guest`** (landing → bounce/stay/register/login) com **status esperado sorteado no spawn** e linhas **`ALERT`** no stderr quando a API diverge. Carga simples (`smoke`, `auth_*`) continua disponível.

### Isolar um ramo (ex.: só cadastro)

O cenário continua `journey_guest`; o que muda é **`config/behavior.json`** (ou outro arquivo via **`--behavior-config`** / `SOLPRAIA_BEHAVIOR_CONFIG`):

Catálogo completo: **[config/behavior-profiles.md](../config/behavior-profiles.md)**.

| Perfil | Arquivo | Efeito |
| --- | --- | --- |
| Só **register** (gates completos) | `config/behavior-register-only.json` | `register=1`, `verification: full` |
| Só **e-mail** pós-cadastro | `config/behavior-register-email-verify-only.json` | `verification: email` |
| E-mail + **telefone** | `config/behavior-register-email-phone-verify-only.json` | `verification: phone` |
| Só API cadastro (`201`) | `config/behavior-register-api-only.json` | `verification: skip` |
| Só **login** | `config/behavior-login-only.json` | `login=1` |

```bash
# uma VU, 3 min, só fluxo de cadastro
./bin/solpraia-load --scenario journey_guest \
  --behavior-config config/behavior-register-only.json \
  --vus 1 --duration 3m
```

Equivalente no `.env`: `SOLPRAIA_BEHAVIOR_CONFIG=config/behavior-register-only.json`. A flag **`--behavior-config`** sobrescreve o env após o carregamento do `.env`.

Ajuste `register.collision_first` (0–1) e `login.wrong_password` no JSON do perfil para testar colisão ou senha errada sem misturar outros ramos. Cenários **`smoke`** / **`auth_*`** são scripts HTTP fixos (outro executor), não a jornada guest.

Com **um único ramo** na landing (só `register`, só `login`, etc.), cada VU executa **uma jornada** e **encerra** — não repete até o fim de `--duration`. O mix padrão (`behavior.json`) continua em loop até o timeout.

---

## Entendimento (resumo)

| Ideia | Significado |
| --- | --- |
| **Usuário real** | Entra na origem (`http://192.168.0.64:8002/`), **espera** (think time), depois escolhe uma ação **permitida naquele momento**. |
| **Hierarquia de rota** | O que pode fazer depende do **estado atual** (visitante na landing ≠ logado no `/app`). Só arestas **pré-definidas** no grafo. |
| **Chance** | Cada aresta tem **probabilidade** (config): ir em frente, desistir, “não fazer nada e sair”. |
| **Plano do agente** | Ao **subir**, o agente já pode ter um **roteiro sorteado** (ex.: “vou tentar cadastro, não vou login”) e, dentro do cadastro, se o sorteio foi **sucesso ou erro proposital** — mas ainda assim chama a **API de verdade** (422, 201, etc.). |
| **Catálogo de capacidades** | O simulador **não inventa** endpoints: só o que está em **OpenAPI `/api/v1`** + **GET web** documentados no Rust (shells Inertia = “páginas” opcionais). |

Isso atende ao que você descreveu: **guest** na raiz, pausa, depois talvez register, login, só olhar a landing, ou **bounce** (sair sem mais requests).

---

## Contrato: resposta esperada + alerta

Antes de cada request, o plano já fixa o **HTTP status esperado** (ex.: login com senha errada → `422`). Após a chamada, `internal/expect` compara:

```text
ALERT loginWithPassword esperado=200 obtido=422 …
```

### Erro fatal vs ALERT {#erro-fatal-vs-alert}

| | **ALERT** | **FALHA** (`Fail`) |
| --- | --- | --- |
| **O quê** | A API respondeu, mas o **status HTTP ≠ o que o plano do passo esperava** (ex.: registry achava que login ia dar `200`, veio `422`). | **Infra ou fluxo quebrado**: erro de **transporte** (`PostJSON` falhou), OTP/verificação sem log, bootstrap esgotou tentativas, cenário HTTP fixo falhou, etc. |
| **Outros VUs** | Continuam | **Fail-fast** — contexto cancelado para todos |
| **Agente** | **Replaneja**: rotas já codificadas — `422` cadastro (conta existe) → login; login fora do plano → novo cadastro (até `maxAuthRecoveryHops`). | Encerra o passo com `FALHA …` |
| **Métricas** | Request conta como falha no collector; contador **`alerts`** no agente | **`errors`** no agente + abort |
| **Exit do binário** | `0` (stderr lista `alerts` como aviso) | `1` se houve `FALHA` ou fail-fast |

**Intenção:** ALERT é “o servidor divergiu do roteiro que **este** agente sorteou”, não necessariamente bug de produção — por isso o simulador tenta **saídas alternativas** antes de desistir só daquele VU. FALHA é “não dá para continuar nem localmente” (rede, timeout OTP, API inacessível).

Mismatch de status ainda aparece nas métricas HTTP agregadas (`errors` do collector = requests com `failed=true`); o **exit 1** do processo segue o contador **`errors` dos agentes** (só `Fail`).

---

## Duas camadas

```text
┌─────────────────────────────────────────────────────────┐
│ 1. INTENT (sorteio no spawn / por sessão)               │
│    Papel, ramo principal, colisões, “quer sucesso?”     │
└───────────────────────────┬─────────────────────────────┘
                            │ guia decisões
┌───────────────────────────▼─────────────────────────────┐
│ 2. EXECUTION (sempre rede real)                         │
│    GET /, POST /api/v1/auth/register, login, …           │
│    Respostas 200/422/401 moldam o próximo estado        │
└─────────────────────────────────────────────────────────┘
```

- **Intent** não substitui o servidor: se o plano era “login com senha errada”, o cliente envia senha errada e **aceita** `422`.
- Se o plano era “cadastro válido” mas a API falha (limite de admins), o agente **replaneja** (hoje: ciclo register em [agent-personalities.md](agent-personalities.md); no modelo: voltar ao nó pai ou encerrar sessão).
- `422` no cadastro com **e-mail/telefone já em uso** → login; `422` de **validação** (ex. telefone inválido) → **não** tenta login com credenciais que nunca foram gravadas (`OwnAccountDuplicate` em `internal/auth`).

---

## Papéis e ponto de entrada

| `role` (agents.json) | Entrada típica | Sessão |
| --- | --- | --- |
| **guest** | `GET /` | Não |
| **admin** / **staff** / **customer** | `GET /` ou deep link futuro | Após login/register |

Guest **não** chama `getAuthMe` com sucesso sem antes passar por um ramo que cria sessão; staff/admin/customer assumem ramos com auth.

---

## Grafo de capacidades (v1 — solpraia-rust atual)

Nós = **estado do agente**. Arestas = **ação** (com `p` em config futura).

### Visitante (guest) — após `GET /`

Estado inicial recomendado: **`landing`**.

Ações permitidas (exemplo — pesos em `config/behavior.json` futuro):

| Decisão | Execução técnica | Notas |
| --- | --- | --- |
| **Olhar e sair (bounce)** | Só `GET /` (+ talvez `GET /api/v1/version`); think; **fim da sessão** | Simula quem abre e fecha |
| **Ficar na landing** | Repetir think na landing; depois re-sortear | “Não fez nada útil” |
| **Ir para cadastro** | `GET /register` (shell) → `POST /api/v1/auth/register` | Virou fluxo **admin** dono |
| **Ir para login** | `GET /login` (shell) → `POST /api/v1/auth/login` | Pode ser staff/admin existente |
| **Explorar público** | `GET /api/v1/version`, links da landing se expuserem mais GET públicos | Sem mutação |

**Hierarquia:** da landing **não** pula para `GET /app` sem aresta de **login bem-sucedido** (middleware auth).

### Cadastro (`register` intent)

Filho de “ir para cadastro”. Já parcialmente implementado em `internal/auth`:

| Decisão (intent) | Payload | Resultado esperado |
| --- | --- | --- |
| Cadastro **válido** (adminN) | `registerAccount` correto | `201` + cookies → portões verify |
| **Colisão** e-mail/telefone | outro admin já no registry | `422` → novo ciclo com dados corretos |
| Desistir após erro | — | transição para `bounce` ou `landing` |

Subgrafo pós-201: **verifyEmail** → **verifyPhone** → (opcional login phone OTP) → `authenticated`.

### Login (`login` intent)

| Decisão (intent) | Payload | Resultado |
| --- | --- | --- |
| Credenciais **certas** | email/senha do adminN | `200` + redirect |
| Credenciais **erradas** (sorteio) | senha inválida | `422` → retry ou desistência |
| Conta inexistente | email aleatório | `422` |

### Autenticado

Estado **`authenticated`** (cookie ou Bearer).

| Decisão | API / GET |
| --- | --- |
| Só validar sessão | `GET /api/v1/auth/me` |
| Ir ao app | `GET /app` |
| Settings | `GET /settings`, `GET /api/v1/settings/profile`, … |
| Bearer paralelo | `POST /api/v1/auth/token` → `getAuthMe` com `Authorization` |
| Logout e sair | `POST /api/v1/auth/logout` → `bounce` |

Staff/customer: quando o produto exigir, arestas extras (`X-Sale-Location-Id`, PDV) entram no mesmo grafo como filhos de `authenticated`.

### Guest QR (futuro)

Rota pública `m/{token}` + APIs guest — ramo separado a partir de `guest` com papel **guest**, sem login; geo/token no intent.

---

## Sorteio no spawn (exemplo agente 1)

Ao criar o agente, um **RNG derivado do ID + seed global** define um **script de alto nível**:

```text
agent_id=1, role=guest
  branch_landing_stay:     30s think na /
  branch_register:         40%  → sim → admin1, senha do config, colisão 15%
  branch_login:            25%  → não nesta sessão
  branch_bounce:           35%  → não (porque register ganhou)
  on_register_invalid:     retry válido (max 12)
  on_login_wrong_password: 20% se entrar no ramo login
```

O agente **“já sabe”** o roteiro; a execução **confirma ou corrige** com a API (ex.: planejou sucesso no login mas sorteou senha errada → `422` → intent diz se tenta de novo ou abandona).

Isso generaliza:

- **register_collision_rate** (já existe),
- futuros `login_wrong_password_rate`, `bounce_rate`, `register_vs_login_weights`.

---

## O que o simulador “sabe” (catálogo fixo)

Fonte da verdade **no alvo**:

| Fonte | Uso no solpraia-go |
| --- | --- |
| [solpraia-rust/docs/openapi-v1.yaml](../../solpraia-rust/docs/openapi-v1.yaml) | Mutações e leituras auth/settings/billing `live` |
| [solpraia-rust/docs/api/README.md](../../solpraia-rust/docs/api/README.md) | Lista `operationId` + status |
| `src/routes/web.rs` | GET shells (landing, login, register, app, …) |

O grafo em código (futuro `internal/behavior/graph.go`) deve ser **versionado com o catálogo**: nova rota `live` → nova aresta; `planned` → não habilitar até estar `live`.

**Proibido:** POST web de domínio sem espelho API (política API-first do Rust).

---

## Configuração (evolução)

| Hoje | Alvo |
| --- | --- |
| `config/agents.json` — papel, ritmo, register | + `config/behavior.json` — pesos por aresta, por papel |
| Cenários `smoke`, `auth_session`, `auth_bearer` | Cenário **`journey`** ou `role` default = guest com grafo landing |

Exemplo futuro (`behavior.json`):

```json
{
  "landing": {
    "think_seconds": [2, 8],
    "edges": {
      "bounce": 0.35,
      "stay": 0.20,
      "register": 0.25,
      "login": 0.20
    }
  },
  "register": {
    "collision_rate": 0.15,
    "give_up_after_validation_error": 0.10
  },
  "login": {
    "wrong_password_rate": 0.20
  }
}
```

`agents.json` continua: **quem** é o agente; `behavior.json`: **como** decide no grafo.

---

## Sessão do visitante (guest) — narrativa

1. `GET http://192.168.0.64:8002/` — carrega landing (HTML/Inertia).
2. Think **2–8 s** (personalidade).
3. Sorteio: **35% bounce** → encerra (métrica: `session_duration`, `requests=1`).
4. Senão **25% register** → shells + `registerAccount` → intent admin1 → OTP se preciso → talvez `getAuthMe` / `GET /app`.
5. Ou **20% login** → tentativa certa/errada conforme intent.
6. Ou **20% stay** → mais think e volta ao passo 3 (com limite de passos por sessão).

Tudo com **um** cookie jar por agente; guest puro nunca obtém cookie de auth a menos que entre no ramo register/login.

---

## Métricas úteis (futuro)

- Por aresta: `landing→register`, `register→422_collision`, `login→422`, `bounce`
- Por `role` e `operationId`
- “Sessões completas” vs bounce

---

## Relação com o código atual

| Peça atual | Papel no modelo |
| --- | --- |
| `internal/agent` (personalidade, identity) | Think, rampa, adminN |
| `internal/registry` + `PlanRegister` | Intent de colisão no register |
| `internal/auth/flow` | Subgrafo register/login/verify |
| `internal/scenario` (smoke, auth_*) | **Atalhos** de teste, não jornada completa |
| **A construir** | `internal/behavior` — grafo, estados, runner de sessão, `behavior.json` |

---

## Próximos passos sugeridos

1. Implementar **`journey_guest`** — apenas nó `landing` + bounce/stay/version + register/login com pesos.
2. Amarrar spawn intent ao RNG (documentado acima).
3. Expandir grafo `authenticated` conforme catálogo API `live`.
4. Guest QR quando a API existir.

Referências: [agent-personalities.md](agent-personalities.md), [config/agents.md](../config/agents.md).