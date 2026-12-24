package agent

import (
	"math/rand"
	"time"
)

// Role is the product-facing archetype of a synthetic user (config/agents.json "role").
//
// Papéis canônicos SolPraia:
//   - admin    — dono; cadastro registerAccount (admin1@…)
//   - staff    — operador da barraca (login; convite futuro)
//   - customer — cliente com conta (pendura / app cliente futuro)
//   - guest    — não logado; rotas públicas (QR m/{token}), sem sessão
type Role string

const (
	RoleAdmin    Role = "admin"
	RoleStaff    Role = "staff"
	RoleCustomer Role = "customer"
	RoleGuest    Role = "guest"
)

// ValidRoles lists accepted config values.
func ValidRoles() []Role {
	return []Role{RoleAdmin, RoleStaff, RoleCustomer, RoleGuest}
}

// RequiresAuth is true for roles that use login/register in auth scenarios.
func (r Role) RequiresAuth() bool {
	switch r {
	case RoleAdmin, RoleStaff, RoleCustomer:
		return true
	default:
		return false
	}
}

// ThinkProfile bounds pause between scenario iterations.
type ThinkProfile struct {
	Min time.Duration
	Max time.Duration
}

// Personality describes how one agent behaves over time (not what HTTP steps it runs).
type Personality struct {
	ID         int
	Role       Role
	Think      ThinkProfile
	StartDelay time.Duration
	Pace       float64
}

// Defaults bundles global knobs before per-agent variation (env / CLI).
type Defaults struct {
	Role          Role
	Think         ThinkProfile
	RampSpread    time.Duration
	PaceMin       float64
	PaceMax       float64
	StartDelayMax time.Duration
}

// DefaultStaffForAuth is the baseline for auth scenarios (role overridden from agents.json).
func DefaultStaffForAuth(think ThinkProfile, rampSpread time.Duration) Defaults {
	return Defaults{
		Role:          RoleAdmin,
		Think:         think,
		RampSpread:    rampSpread,
		PaceMin:       0.85,
		PaceMax:       1.15,
		StartDelayMax: rampSpread,
	}
}

// SpawnPersonalities creates n distinct agents from defaults (ramp + pace jitter).
func SpawnPersonalities(n int, def Defaults, seed int64) []Personality {
	if n < 1 {
		return nil
	}
	if def.Role == "" {
		def.Role = RoleGuest
	}
	if def.PaceMin <= 0 {
		def.PaceMin = 1
	}
	if def.PaceMax < def.PaceMin {
		def.PaceMax = def.PaceMin
	}
	if def.StartDelayMax <= 0 {
		def.StartDelayMax = def.RampSpread
	}

	rng := rand.New(rand.NewSource(seed))
	out := make([]Personality, n)

	for i := range out {
		id := i + 1
		var start time.Duration
		if def.StartDelayMax > 0 && n > 1 {
			start = time.Duration(rng.Int63n(int64(def.StartDelayMax) + 1))
		}
		pace := def.PaceMin
		if span := def.PaceMax - def.PaceMin; span > 0 {
			pace += rng.Float64() * span
		}

		out[i] = Personality{
			ID:         id,
			Role:       def.Role,
			Think:      def.Think,
			StartDelay: start,
			Pace:       pace,
		}
	}

	return out
}

// ThinkPause returns the sleep duration before the next iteration for this agent.
func (p Personality) ThinkPause(rng *rand.Rand) time.Duration {
	min := p.Think.Min
	max := p.Think.Max
	if p.Pace > 0 && p.Pace != 1 {
		min = time.Duration(float64(min) * p.Pace)
		max = time.Duration(float64(max) * p.Pace)
	}
	if max < min {
		max = min
	}
	if max <= 0 {
		return 0
	}
	if max == min {
		return min
	}
	delta := max - min
	return min + time.Duration(rng.Int63n(int64(delta)+1))
}