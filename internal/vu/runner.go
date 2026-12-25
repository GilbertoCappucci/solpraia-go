package vu

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/solpraia/solpraia-go/internal/agent"
	"github.com/solpraia/solpraia-go/internal/auth"
	"github.com/solpraia/solpraia-go/internal/agentlog"
	"github.com/solpraia/solpraia-go/internal/behavior"
	"github.com/solpraia/solpraia-go/internal/client"
	"github.com/solpraia/solpraia-go/internal/metrics"
	"github.com/solpraia/solpraia-go/internal/registry"
	"github.com/solpraia/solpraia-go/internal/runcontrol"
	"github.com/solpraia/solpraia-go/internal/scenario"
)

// Options configure a load run.
type Options struct {
	VUs         int
	ThinkMin    time.Duration
	ThinkMax    time.Duration
	HTTPTimeout time.Duration
}

// RunConfig binds scenario, personalities, and auth settings.
type RunConfig struct {
	BaseURL  string
	Scenario scenario.Definition
	Opts     Options
	Coll     *metrics.Collector

	Identity agent.IdentityConfig
	Auth     auth.Config
	Ramp     time.Duration
	Seed     int64

	Registry            *registry.Registry
	PersonalityDefaults agent.Defaults
	Logs                *agentlog.Registry
	Abort               *runcontrol.Controller
}

// Run executes until ctx is cancelled.
func Run(ctx context.Context, cfg RunConfig) error {
	opts := cfg.Opts
	if opts.VUs < 1 {
		opts.VUs = 1
	}
	if opts.ThinkMax < opts.ThinkMin {
		opts.ThinkMax = opts.ThinkMin
	}
	if opts.HTTPTimeout <= 0 {
		opts.HTTPTimeout = 30 * time.Second
	}
	if cfg.Seed == 0 {
		cfg.Seed = time.Now().UnixNano()
	}
	if cfg.Registry == nil {
		cfg.Registry = registry.New()
	}
	if cfg.Logs == nil {
		cfg.Logs = agentlog.NewRegistry(opts.VUs)
	}

	personalities := agent.SpawnPersonalities(opts.VUs, cfg.PersonalityDefaults, cfg.Seed)

	abort := cfg.Abort
	if abort == nil {
		abort = runcontrol.New(ctx)
	}
	if cfg.Logs != nil {
		cfg.Logs.SetAbortController(func(_ int, reason string) {
			abort.Abort(reason)
		})
	}
	workerCtx := abort.Context()

	var wg sync.WaitGroup
	for i := 0; i < opts.VUs; i++ {
		wg.Add(1)
		p := personalities[i]
		go func(person agent.Personality) {
			defer wg.Done()
			worker(workerCtx, cfg, person)
		}(p)
	}
	wg.Wait()
	return nil
}

func worker(ctx context.Context, cfg RunConfig, person agent.Personality) {
	rng := rand.New(rand.NewSource(cfg.Seed + int64(person.ID)*9973))

	if person.StartDelay > 0 {
		select {
		case <-ctx.Done():
			return
		case <-time.After(person.StartDelay):
		}
	}

	switch cfg.Scenario.Kind {
	case scenario.KindAuthSession, scenario.KindAuthBearer:
		runAuthWorker(ctx, cfg, person, rng)
	case scenario.KindJourneyGuest:
		runGuestWorker(ctx, cfg, person, rng)
	default:
		runHTTPWorker(ctx, cfg, person, rng)
	}
}

func runGuestWorker(ctx context.Context, cfg RunConfig, person agent.Personality, rng *rand.Rand) {
	behavior.RunGuestLoop(
		ctx,
		person.ID,
		cfg.BaseURL,
		cfg.Opts.HTTPTimeout,
		cfg.Identity,
		cfg.Auth,
		cfg.Registry,
		rng,
		cfg.Coll,
		cfg.Logs,
	)
}

func runHTTPWorker(ctx context.Context, cfg RunConfig, person agent.Personality, rng *rand.Rand) {
	log := cfg.Logs.For(person.ID)
	c, err := client.New(cfg.BaseURL, cfg.Opts.HTTPTimeout)
	if err != nil {
		cfg.Coll.Record(0, 0, true)
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		log.Doing("cenário HTTP " + cfg.Scenario.Name)
		latencies, runErr := scenario.RunOnce(c, cfg.Scenario)
		if runErr != nil {
			var last time.Duration
			if len(latencies) > 0 {
				last = latencies[len(latencies)-1]
			}
			cfg.Coll.Record(0, last, true)
			log.Fail("cenário HTTP "+cfg.Scenario.Name, runErr.Error())
			return
		} else {
			var last time.Duration
			for _, d := range latencies {
				cfg.Coll.Record(200, d, false)
				last = d
			}
			log.OK(cfg.Scenario.Name, 200, last)
		}

		if !sleep(ctx, person.ThinkPause(rng)) {
			return
		}
	}
}

func runAuthWorker(ctx context.Context, cfg RunConfig, person agent.Personality, rng *rand.Rand) {
	log := cfg.Logs.For(person.ID)
	c, err := client.New(cfg.BaseURL, cfg.Opts.HTTPTimeout)
	if err != nil {
		cfg.Coll.Record(0, 0, true)
		return
	}

	id := agent.NewIdentity(person.ID, cfg.Identity)
	authCfg := cfg.Auth
	authCfg.Identity = cfg.Identity
	flow := &auth.Flow{Client: c, Config: authCfg, Metrics: cfg.Coll}

	bootstrapCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	err = flow.Bootstrap(bootstrapCtx, id, cfg.Registry, rng)
	cancel()
	if err != nil {
		cfg.Coll.Record(0, 0, true)
		log.Fail("bootstrap", err.Error())
		return
	}
	log.Doing("autenticado; loop getAuthMe")

	if cfg.Scenario.Kind == scenario.KindAuthBearer {
		if _, err := flow.IssueBearer(id); err != nil {
			cfg.Coll.Record(0, 0, true)
			log.Fail("issueAuthToken", err.Error())
			return
		}
	}

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		email, err := flow.GetMe()
		if err != nil {
			cfg.Coll.Record(401, 0, true)
			log.Fail("getAuthMe", err.Error())
			return
		}
		if email != id.Email {
			cfg.Coll.Record(200, 0, true)
			log.Fail("getAuthMe", fmt.Sprintf("e-mail obtido %q != %q", email, id.Email))
			return
		}

		if !sleep(ctx, person.ThinkPause(rng)) {
			return
		}
	}
}

func sleep(ctx context.Context, d time.Duration) bool {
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