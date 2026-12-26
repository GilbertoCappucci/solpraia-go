# Simulador — ficha humano (`HumanAgent`)

**Um comando**, spawn **em runtime** (nada pré-gravado):

```bash
go run ./cmd/solpraia simulate run -n 30 -verbose
```

| Flag | Uso |
| --- | --- |
| `-n` | Quantos humanos (índice 1…n) |
| `-batch` | Prefixo do `agent_id` (opcional) |
| `-seed` | **Opcional** — repetir o mesmo jitter de personalidade/cenário; **sem** `-seed` = sorteio novo a cada execução |
| `-dry-run` | Só imprime fichas spawnadas |
| `SOLPRAIA_SIM_PASSWORD` | Senha dos `adminN` em modo **indexed** (`.env`) |

## Duas ideias do legado (`solpraia-load`) fundidas

1. **Identidade** — `identity.mode` em [human-template.json](human-template.json):
   - **`indexed`** (padrão): `admin1@…`, telefone `+5511900000001` — definido só pelo **índice**, não pelo seed.
   - **`random`**: nomes/e-mails dos [pools.json](pools.json).

2. **Personalidade** — `role`, `pace`, `start_delay_ms`, think — sorteados **na execução** (seed de runtime ou `-seed` para replay).

Depois do spawn: `register` / `login` → funnel (`resolveAuthBootstrap`).

Histórico do simulador antigo: [legacy.md](legacy.md).

## Tempos de comportamento (`human-template.json` → `behavior`)

| Campo | Quando |
| --- | --- |
| `personality.start_delay_ms` min/max | Antes de tudo (abrir o app / entrar na fila). |
| `behavior.auth_think_delay_ms` | Depois do `start_delay`, **antes** do POST register/login (“digitando”). |
| `behavior.think_delay_ms` | **Depois** do auth, **antes** do funnel `-auto`. |
| `behavior.funnel_step_think_ms` | **Cada passo** do funnel, após o bootstrap e **antes** do `auto_run`. |
| `personality.pace_min` / `pace_max` | Multiplica todos os thinks acima (por agente). |

OTP:

| Campo | Efeito |
| --- | --- |
| `otp_retry_max` | Tentativas de resend (e nova verify se POST com `${code}` falhar). |
| `resend_cooldown_respect` | Se o Rust responder `*-throttled` sem `debug_code`, espera `resend_cooldown_seconds` e tenta de novo. |
| `resend_cooldown_seconds.email` / `.phone` | Alinhar com `email_otp_resend_seconds` / `phone_otp_resend_seconds` no solpraia-rust (default 10). |

Cada pausa imprime na tela: `[simulate] esperando 1.2s — …` (sempre, sem precisar de `-verbose`).

`api funnel -auto` **não** usa essas pausas (`timing` nil); só `simulate run`.