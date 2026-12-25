# Perfis `behavior-*-only.json`

Use com cenário **`journey_guest`** e um perfil de comportamento:

```bash
./bin/solpraia-load --scenario journey_guest \
  --behavior-config config/behavior-register-email-verify-only.json \
  --vus 1 --duration 30m
```

No `.env`: `SOLPRAIA_BEHAVIOR_CONFIG=config/behavior-register-email-verify-only.json` (a flag `--behavior-config` sobrescreve).

Cada perfil com **um único ramo** na landing encerra o agente após **uma jornada** (não repete até o `--duration`).

| Arquivo | Ramo | O que exercita |
| --- | --- | --- |
| `behavior-bounce-only.json` | bounce | `GET /` → sai |
| `behavior-stay-only.json` | stay | landing + `GET /api/v1/version` (3 rodadas) |
| `behavior-register-only.json` | register | cadastro válido + verificação **completa** (e-mail, telefone, OTP login se houver) |
| `behavior-register-api-only.json` | register | `registerAccount` → `201` apenas (`verification: skip`) |
| `behavior-register-email-verify-only.json` | register | cadastro + **só** `verifyEmail` (`verification: email`) |
| `behavior-register-email-phone-verify-only.json` | register | cadastro + e-mail + **telefone** (`verification: phone`) |
| `behavior-register-collision-only.json` | register | primeiro POST com colisão `422`, depois cadastro válido + gates |
| `behavior-login-only.json` | login | `loginWithPassword` com credenciais corretas (sem pós-login) |
| `behavior-login-wrong-password-only.json` | login | senha errada → esperado `422` |
| `behavior-login-gates-only.json` | login | login OK + `ContinueFromRedirect` (portões OTP) |
| `behavior-login-me-only.json` | login | login OK + gates + `GET /api/v1/auth/me` |

Mix realista (vários ramos, loop até o timeout): `config/behavior.json`.

## OTP

Perfis que passam por verificação ou `after_success` **gates/me** exigem:

```bash
SOLPRAIA_OTP_LOG_PATH=/caminho/para/log-do-solpraia-rust
```

`behavior-register-api-only` **não** precisa de OTP.

Vários VUs no mesmo log: o simulador associa o código ao `admin{N}@…` / telefone do agente (não usa “o último 6 dígitos do arquivo” quando a identidade está definida).

## Campos extras no JSON

| Campo | Valores | Uso |
| --- | --- | --- |
| `register.verification` | `full` (padrão), `email`, `phone`, `skip` | Profundidade após `201` no cadastro |
| `register.collision_first` | 0–1 | Chance de primeiro `register` com e-mail/telefone de outro agente |
| `login.wrong_password` | 0–1 | Login com senha inválida |
| `login.after_success` | `stop` (padrão), `gates`, `me` | Após login `200`/`201` |

Referência do modelo: [docs/behavior-model.md](../docs/behavior-model.md).