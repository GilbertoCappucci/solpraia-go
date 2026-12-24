# Configuração de agentes (`agents.json`)

Comportamento dos **agentes sintéticos** (papel, ritmo, cadastro, identidade) neste JSON. O **`.env`** continua para alvo (`BASE_URL`), cenário, VUs, duração e OTP log.

## Arquivo

```bash
cp config/agents.example.json config/agents.json
```

`SOLPRAIA_AGENTS_CONFIG` ou `--agents-config` para outro caminho. `config/agents.json` está no **gitignore** (senha).

## Papéis (`role`) — canônicos

| Valor | Quem é | Auth / cadastro |
| --- | --- | --- |
| **`admin`** | Dono do estabelecimento | `registerAccount` / login — padrão atual (`admin1@…`) |
| **`staff`** | Operador da barraca | Login (convite staff futuro); prefixos default `staff1@` |
| **`customer`** | Cliente com conta | Login/cadastro cliente (futuro); prefixo `customer1@` |
| **`guest`** | **Não logado** | Sem sessão; rotas públicas / cardápio QR — cenários sem login |

Valor legado `anonymous` é tratado como **`guest`**.

Cenários **`auth_session`** / **`auth_bearer`** exigem papel com auth (`admin`, `staff`, `customer`). **`guest`** usa só fluxos públicos (ex. smoke / guest API quando existir).

### Prefixos de identidade

Se `email_prefix` / `name_prefix` estiverem vazios, o simulador preenche conforme o `role` (`admin` → `admin`/`Admin`, `staff` → `staff`/`Staff`, etc.). **`guest`** não usa bloco `identity` na prática.

## Precedência

1. Flags CLI (`--think-min`, …)
2. `SOLPRAIA_*` no `.env` (quando definido)
3. `config/agents.json`
4. Defaults no código

## Demais campos

| Seção | Campo | Descrição |
| --- | --- | --- |
| `identity` | `email_domain`, `password` | Contas sintéticas autenticadas |
| `personality` | `think_min` / `think_max`, `ramp_spread`, `pace_min` / `pace_max` | Ritmo entre iterações; `pace` &gt; 1 = mais lento |
| `behavior.json` → `timing` | `step_*`, `form_*`, `session_gap_*` | Pausas na jornada guest (ler página, preencher form) |
| `behavior.json` → `landing` | `think_min` / `think_max` | Tempo na home antes de decidir |
| `register` | `collision_rate`, `max_attempts` | Colisões aleatórias no cadastro |

Referência: [docs/agent-personalities.md](../docs/agent-personalities.md).