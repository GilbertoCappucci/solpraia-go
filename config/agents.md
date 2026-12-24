# Configuração de agentes (`agents.json`)

Comportamento dos **agentes sintéticos** (papel, ritmo, cadastro, identidade adminN) fica neste arquivo JSON. O **`.env`** continua para alvo (`BASE_URL`), cenário, VUs, duração e OTP log.

## Arquivo

```bash
cp config/agents.example.json config/agents.json
```

Caminho alternativo: `SOLPRAIA_AGENTS_CONFIG=/outro/agents.json` ou flag `--agents-config`.

`config/agents.json` está no **`.gitignore`** (senha).

## Precedência

1. **Flags CLI** — `--think-min`, `--vus`, etc.
2. **Variáveis `SOLPRAIA_*`** no shell / `.env` — sobrescrevem o JSON quando definidas.
3. **`config/agents.json`**
4. **Defaults no código**

## Campos

| Seção | Campo | Descrição |
| --- | --- | --- |
| `role` | | `staff`, `admin`, `guest`, `anonymous` — arquétipo (`SpawnPersonalities`) |
| `identity` | `email_domain` | Domínio (`admin1@…`) |
| | `password` | Senha compartilhada dos adminN |
| | `email_prefix` | Default `admin` → `admin1@` |
| | `name_prefix` | Default `Admin` → `Admin1` |
| `personality` | `think_min` / `think_max` | Pausa entre iterações (`50ms`, `2s`) |
| | `ramp_spread` | Máx. atraso inicial por agente |
| | `pace_min` / `pace_max` | Multiplicador de velocidade (0.85–1.15) |
| `register` | `collision_rate` | 0–1 — chance de e-mail/telefone duplicado |
| | `max_attempts` | Tentativas de cadastro antes de desistir |

Referência: [docs/agent-personalities.md](../docs/agent-personalities.md).