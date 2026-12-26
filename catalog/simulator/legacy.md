# Simulador legado (`solpraia-load`)

Antes deste modelo existia o binário **`solpraia-load`** no mesmo repositório (removido em `68f85ac`, ainda visível no Git).

```bash
git show 68f85ac^:README.md
git show 68f85ac^:internal/agent/identity.go
git show 68f85ac^:docs/behavior-model.md
```

## O que reutilizamos

| Legado | Hoje (`internal/simulator`) |
| --- | --- |
| `Identity` adminN + telefone `1190000000n` | `identity_indexed.go`, `identity.mode: indexed` |
| `Personality` role, pace, start_delay, think | `personality.go` + `HumanAgent.personality` |
| Papéis `admin` / `staff` / `customer` / `guest` | `role.go` |
| VUs paralelos, behavior.json, OTP por log | **planejado** — funnel + orchestrator já cobrem o funil |

## O que é novo

- Um comando: `simulate run -n N` gera e executa **no mesmo processo** (sem arquivo de lote).
- `-seed` opcional só para **repetir** o mesmo jitter de personalidade (debug); padrão = aleatório em runtime.
- Navegação via `resolveAuthBootstrap` + `catalog/funnel.json`.