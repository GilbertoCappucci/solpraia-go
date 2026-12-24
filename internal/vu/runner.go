package vu

import (
	"context"
	"math/rand"
	"sync"
	"time"

	"github.com/solpraia/solpraia-go/internal/client"
	"github.com/solpraia/solpraia-go/internal/metrics"
	"github.com/solpraia/solpraia-go/internal/scenario"
)

// Options configure a load run.
type Options struct {
	VUs        int
	ThinkMin   time.Duration
	ThinkMax   time.Duration
	HTTPTimeout time.Duration
}

// Run executes def until ctx is cancelled, recording metrics.
func Run(ctx context.Context, baseURL string, def scenario.Definition, opts Options, coll *metrics.Collector) error {
	if opts.VUs < 1 {
		opts.VUs = 1
	}
	if opts.ThinkMax < opts.ThinkMin {
		opts.ThinkMax = opts.ThinkMin
	}
	if opts.HTTPTimeout <= 0 {
		opts.HTTPTimeout = 30 * time.Second
	}

	var wg sync.WaitGroup
	for i := 0; i < opts.VUs; i++ {
		wg.Add(1)
		go func(vuID int) {
			defer wg.Done()
			worker(ctx, vuID, baseURL, def, opts, coll)
		}(i + 1)
	}
	wg.Wait()
	return nil
}

func worker(ctx context.Context, vuID int, baseURL string, def scenario.Definition, opts Options, coll *metrics.Collector) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(vuID)*9973))

	c, err := client.New(baseURL, opts.HTTPTimeout)
	if err != nil {
		coll.Record(0, 0, true)
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		latencies, runErr := scenario.RunOnce(c, def)
		if runErr != nil {
			var last time.Duration
			if len(latencies) > 0 {
				last = latencies[len(latencies)-1]
			}
			coll.Record(0, last, true)
		} else {
			for _, d := range latencies {
				coll.Record(200, d, false)
			}
		}

		sleep := thinkTime(rng, opts.ThinkMin, opts.ThinkMax)
		if sleep <= 0 {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(sleep):
		}
	}
}

func thinkTime(rng *rand.Rand, min, max time.Duration) time.Duration {
	if max <= 0 {
		return 0
	}
	if max == min {
		return min
	}
	delta := max - min
	return min + time.Duration(rng.Int63n(int64(delta)+1))
}