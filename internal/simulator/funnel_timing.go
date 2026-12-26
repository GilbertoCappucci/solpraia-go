package simulator

import (
	"math/rand"

	"github.com/GilbertoCappucci/solpraia-go/internal/funnel"
)

// FunnelTiming monta pausas/OTP do agente para funnel.RunAuto.
func FunnelTiming(agent *HumanAgent) *funnel.Timing {
	if agent == nil {
		return nil
	}
	rng := rand.New(rand.NewSource(agent.Meta.PersonalityRNGSeed + int64(agent.Meta.Index)*1_000_003 + 17))
	person := agent.Personality
	return &funnel.Timing{
		StepThinkMS: func() int {
			return person.FunnelStepThinkMS(rng)
		},
		OTPRetryMax:            agent.Behavior.OTPRetryMax,
		ResendCooldownRespect:  agent.Behavior.ResendCooldownRespect,
		ResendCooldownEmailSec: agent.Behavior.ResendCooldownEmailSec,
		ResendCooldownPhoneSec: agent.Behavior.ResendCooldownPhoneSec,
	}
}