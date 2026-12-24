package behavior

import (
	"context"
	"math/rand"
	"time"

	"github.com/solpraia/solpraia-go/internal/agentlog"
	"github.com/solpraia/solpraia-go/internal/config"
)

func randomBetween(rng *rand.Rand, min, max time.Duration) time.Duration {
	if max <= min {
		return min
	}
	return min + time.Duration(rng.Int63n(int64(max-min)+1))
}

// PauseLanding simulates reading the landing page.
func PauseLanding(ctx context.Context, rng *rand.Rand, log *agentlog.Agent) bool {
	min, max := config.LandingThink()
	d := randomBetween(rng, min, max)
	return pauseHuman(ctx, log, "lendo a página inicial", d)
}

func pauseStep(ctx context.Context, rng *rand.Rand, log *agentlog.Agent, label string) bool {
	smin, smax, _, _, _, _ := config.TimingBounds()
	d := randomBetween(rng, smin, smax)
	return pauseHuman(ctx, log, label, d)
}

func pauseForm(ctx context.Context, rng *rand.Rand, log *agentlog.Agent, label string) bool {
	_, _, fmin, fmax, _, _ := config.TimingBounds()
	d := randomBetween(rng, fmin, fmax)
	return pauseHuman(ctx, log, label, d)
}

func pauseSessionGap(ctx context.Context, rng *rand.Rand, log *agentlog.Agent) bool {
	_, _, _, _, gmin, gmax := config.TimingBounds()
	d := randomBetween(rng, gmin, gmax)
	return pauseHuman(ctx, log, "pausa entre sessões", d)
}

func pauseHuman(ctx context.Context, log *agentlog.Agent, reason string, d time.Duration) bool {
	if log != nil {
		log.Doing(fmtPause(reason, d))
	}
	return sleepCtx(ctx, d)
}

func fmtPause(reason string, d time.Duration) string {
	return reason + " (~" + d.Round(time.Second).String() + ")"
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return true
	}
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}