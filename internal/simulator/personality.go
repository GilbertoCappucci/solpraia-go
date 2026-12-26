package simulator

import "math/rand"

// Personality ritmo do agente (separado de identidade/credenciais — solpraia-load).
type Personality struct {
	Role         Role    `json:"role"`
	StartDelayMS int     `json:"start_delay_ms"`
	Pace         float64 `json:"pace"`
	ThinkMinMS   int     `json:"think_min_ms"`
	ThinkMaxMS   int     `json:"think_max_ms"`
	AuthThinkMinMS      int `json:"auth_think_min_ms"`
	AuthThinkMaxMS      int `json:"auth_think_max_ms"`
	FunnelThinkMinMS    int `json:"funnel_think_min_ms"`
	FunnelThinkMaxMS    int `json:"funnel_think_max_ms"`
}

// ThinkPauseMS pausa pós-login antes do funnel (jitter + pace).
func (p Personality) ThinkPauseMS(rng *rand.Rand) int {
	return p.pauseMS(rng, p.ThinkMinMS, p.ThinkMaxMS)
}

// AuthThinkPauseMS pausa antes de register/login (digitando credenciais).
func (p Personality) AuthThinkPauseMS(rng *rand.Rand) int {
	return p.pauseMS(rng, p.AuthThinkMinMS, p.AuthThinkMaxMS)
}

// FunnelStepThinkMS pausa a cada passo do funnel antes do auto_run.
func (p Personality) FunnelStepThinkMS(rng *rand.Rand) int {
	return p.pauseMS(rng, p.FunnelThinkMinMS, p.FunnelThinkMaxMS)
}

func (p Personality) pauseMS(rng *rand.Rand, min, max int) int {
	if p.Pace > 0 && p.Pace != 1 {
		min = int(float64(min) * p.Pace)
		max = int(float64(max) * p.Pace)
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
	return min + rng.Intn(max-min+1)
}

func spawnPersonality(rng *rand.Rand, cat *Catalog, index, count int) Personality {
	t := cat.Template.Personality
	role := Role(t.DefaultRole)
	if role == "" {
		role = RoleAdmin
	}

	var startMS int
	minRamp := t.StartDelayMS.Min
	maxRamp := t.StartDelayMS.Max
	if maxRamp < minRamp {
		maxRamp = minRamp
	}
	switch {
	case maxRamp > minRamp:
		startMS = minRamp + rng.Intn(maxRamp-minRamp+1)
	case maxRamp > 0:
		startMS = rng.Intn(maxRamp + 1)
	}

	paceMin := t.PaceMin
	paceMax := t.PaceMax
	if paceMin <= 0 {
		paceMin = 1
	}
	if paceMax < paceMin {
		paceMax = paceMin
	}
	pace := paceMin
	if span := paceMax - paceMin; span > 0 {
		pace += rng.Float64() * span
	}

	thinkMin := cat.Template.Behavior.ThinkDelayMS.Min
	thinkMax := cat.Template.Behavior.ThinkDelayMS.Max
	if thinkMax < thinkMin {
		thinkMax = thinkMin + 500
	}
	authMin, authMax := cat.Template.Behavior.AuthThinkDelayMS.Min, cat.Template.Behavior.AuthThinkDelayMS.Max
	if authMax < authMin {
		authMax = authMin
	}
	if authMin == 0 && authMax == 0 {
		authMin, authMax = thinkMin, thinkMax
	}
	funnelMin, funnelMax := cat.Template.Behavior.FunnelStepThinkMS.Min, cat.Template.Behavior.FunnelStepThinkMS.Max
	if funnelMax < funnelMin {
		funnelMax = funnelMin
	}
	if funnelMin == 0 && funnelMax == 0 {
		funnelMin, funnelMax = thinkMin, thinkMax
	}

	return Personality{
		Role:              role,
		StartDelayMS:      startMS,
		Pace:              pace,
		ThinkMinMS:        thinkMin,
		ThinkMaxMS:        thinkMax,
		AuthThinkMinMS:    authMin,
		AuthThinkMaxMS:    authMax,
		FunnelThinkMinMS:  funnelMin,
		FunnelThinkMaxMS:  funnelMax,
	}
}