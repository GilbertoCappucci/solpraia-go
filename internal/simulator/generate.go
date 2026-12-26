package simulator

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// GenerateOpts parâmetros de spawn em runtime (um lote).
type GenerateOpts struct {
	BatchID      string
	Index        int
	Count        int
	PersonalityRNGSeed int64
	Replayable   bool
	Password     string // shared env (indexed/load); vazio = regra do modo
}

// BatchMeta resumo do spawn (nada persistido em disco).
type BatchMeta struct {
	BatchID            string
	Count              int
	PersonalityRNGSeed int64
	Replayable         bool
	IdentityMode       string
}

// GenerateHuman cria ficha no ato da execução (índice + jitter de personalidade).
func GenerateHuman(cat *Catalog, opts GenerateOpts) (*HumanAgent, error) {
	if cat == nil {
		return nil, fmt.Errorf("catalog ausente")
	}
	if opts.Index < 1 {
		return nil, fmt.Errorf("index deve ser >= 1")
	}
	rng := rand.New(rand.NewSource(opts.PersonalityRNGSeed + int64(opts.Index)*1_000_003))

	person := spawnPersonality(rng, cat, opts.Index, opts.Count)
	mode := strings.TrimSpace(cat.Template.Identity.Mode)

	var ident Identity
	var contact Contact
	var creds Credentials
	var err error

	switch mode {
	case "random":
		ident, contact, creds = buildRandomIdentity(rng, cat, opts.Password)
	default:
		idxCfg := IndexedIdentityConfig{
			EmailDomain: cat.Template.Identity.Indexed.EmailDomain,
			EmailPrefix: cat.Template.Identity.Indexed.EmailPrefix,
			NamePrefix:  cat.Template.Identity.Indexed.NamePrefix,
			Password:    opts.Password,
			PasswordLen: cat.Template.Random.PasswordLength,
		}
		if idxCfg.EmailDomain == "" {
			idxCfg.EmailDomain = cat.Template.Meta.EmailDomain
		}
		role := person.Role
		if dr := Role(cat.Template.Identity.Indexed.DefaultRole); dr != "" {
			role = dr
		}
		ident, contact, creds, err = BuildIndexed(opts.Index, role, idxCfg)
		if err != nil {
			return nil, err
		}
	}

	agentID := fmt.Sprintf("%s-%s-%04d", cat.Template.Meta.IDPrefix, opts.BatchID, opts.Index)
	if opts.BatchID == "" {
		agentID = fmt.Sprintf("%s-%04d", cat.Template.Meta.IDPrefix, opts.Index)
	}

	authEntry := AuthPathRegisterNew
	if weightedBool(rng, cat.Template.AuthPathWeights["register_new"]) == false {
		authEntry = AuthPathLoginExisting
	}
	if !person.Role.RequiresAuth() {
		authEntry = AuthPathRegisterNew
	}

	authMode := AuthModeSessionCookie
	if weightedBool(rng, cat.Template.Client.AuthModeWeights["bearer_token"]) {
		authMode = AuthModeBearerToken
	}

	authThink := person.AuthThinkPauseMS(rng)
	think := person.ThinkPauseMS(rng)

	return &HumanAgent{
		Meta: AgentMeta{
			AgentID:            agentID,
			BatchID:            opts.BatchID,
			Index:              opts.Index,
			IdentityMode:       mode,
			PersonalityRNGSeed: opts.PersonalityRNGSeed,
			Replayable:         opts.Replayable,
			CreatedAt:          time.Now().UTC(),
		},
		Personality: person,
		Identity:    ident,
		Credentials: creds,
		Contact:     contact,
		Client: ClientProfile{
			DeviceName:    pick(rng, cat.Pools.DeviceNames, "SolPraia Simulator"),
			AuthMode:      authMode,
			RememberLogin: weightedBool(rng, cat.Template.Client.RememberLoginWeights["true"]),
		},
		Locale: LocaleProfile{
			UILocale: pick(rng, cat.Pools.UILocales, "pt_BR"),
		},
		AuthPath: authEntry,
		Security: SecurityProfile{
			TwoFactorEnabled: false,
			PasskeyCapable:   rng.Float64() < 0.15,
		},
		Billing: BillingIntent{
			PlanIntent:          pick(rng, cat.Pools.PlanIntents, "unset"),
			PaymentMethodIntent: pick(rng, cat.Pools.PaymentMethodIntents, "unset"),
		},
		Behavior: Behavior{
			AuthThinkMS:            authThink,
			ThinkDelayMS:           think,
			OTPRetryMax:            cat.Template.Behavior.OTPRetryMax,
			ResendCooldownRespect:  cat.Template.Behavior.ResendCooldownRespect,
			ResendCooldownEmailSec: cat.Template.Behavior.ResendCooldownSeconds.Email,
			ResendCooldownPhoneSec: cat.Template.Behavior.ResendCooldownSeconds.Phone,
		},
		Scenario: Scenario{
			Goal:      pick(rng, cat.Pools.ScenarioGoals, "reach_app"),
			StopAfter: pick(rng, cat.Pools.ScenarioStopAfter, "app"),
		},
	}, nil
}

// GenerateBatch gera count agentes nesta execução (seed 0 = aleatório runtime).
func GenerateBatch(cat *Catalog, count int, batchID string, seed int64, password string) ([]*HumanAgent, BatchMeta, error) {
	if count < 1 {
		return nil, BatchMeta{}, fmt.Errorf("count deve ser >= 1")
	}
	if batchID == "" {
		batchID = fmt.Sprintf("run%d", time.Now().Unix()%1_000_000)
	}
	replayable := seed != 0
	personalitySeed := seed
	if personalitySeed == 0 {
		personalitySeed = time.Now().UnixNano()
	}
	meta := BatchMeta{
		BatchID:            batchID,
		Count:              count,
		PersonalityRNGSeed: personalitySeed,
		Replayable:         replayable,
		IdentityMode:       cat.Template.Identity.Mode,
	}
	out := make([]*HumanAgent, 0, count)
	for i := 1; i <= count; i++ {
		a, err := GenerateHuman(cat, GenerateOpts{
			BatchID:            batchID,
			Index:              i,
			Count:              count,
			PersonalityRNGSeed: personalitySeed,
			Replayable:         replayable,
			Password:           password,
		})
		if err != nil {
			return out, meta, err
		}
		out = append(out, a)
	}
	return out, meta, nil
}

func pick(rng *rand.Rand, items []string, fallback string) string {
	if len(items) == 0 {
		return fallback
	}
	return items[rng.Intn(len(items))]
}

func weightedBool(rng *rand.Rand, trueWeight float64) bool {
	if trueWeight <= 0 {
		return false
	}
	if trueWeight >= 1 {
		return true
	}
	return rng.Float64() < trueWeight
}

func slugASCII(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		}
	}
	out := b.String()
	if out == "" {
		return "user"
	}
	return out
}

func randomPassword(rng *rand.Rand, n int) string {
	if n < 8 {
		n = 8
	}
	const (
		lower = "abcdefghijkmnopqrstuvwxyz"
		upper = "ABCDEFGHJKLMNPQRSTUVWXYZ"
		digit = "23456789"
		spec  = "!@#$%"
	)
	all := lower + upper + digit + spec
	buf := make([]byte, n)
	buf[0] = lower[rng.Intn(len(lower))]
	buf[1] = upper[rng.Intn(len(upper))]
	buf[2] = digit[rng.Intn(len(digit))]
	buf[3] = spec[rng.Intn(len(spec))]
	for i := 4; i < n; i++ {
		buf[i] = all[rng.Intn(len(all))]
	}
	rng.Shuffle(n, func(i, j int) { buf[i], buf[j] = buf[j], buf[i] })
	return string(buf)
}