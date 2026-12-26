package simulator

import "math/rand"

// Personality ritmo do agente (separado de identidade/credenciais — solpraia-load).
type Personality struct {
	Role         Role    `json:"role"`
	StartDelayMS int     `json:"start_delay_ms"`
	Pace         float64 `json:"pace"`
	ThinkMinMS   int     `json:"think_min_ms"`
	ThinkMaxMS   int     `json:"think_max_ms"`
}

// ThinkPauseMS pausa antes do próximo passo (jitter + pace).
func (p Personality) ThinkPauseMS(rng *rand.Rand) int {
	min := p.ThinkMinMS
	max := p.ThinkMaxMS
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
	maxRamp := t.StartDelayMS.Max
	if maxRamp > 0 && count > 1 {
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

	return Personality{
		Role:         role,
		StartDelayMS: startMS,
		Pace:         pace,
		ThinkMinMS:   thinkMin,
		ThinkMaxMS:   thinkMax,
	}
}