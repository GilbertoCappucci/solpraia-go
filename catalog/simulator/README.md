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