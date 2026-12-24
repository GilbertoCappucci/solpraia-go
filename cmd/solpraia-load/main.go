package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/solpraia/solpraia-go/internal/config"
	"github.com/solpraia/solpraia-go/internal/metrics"
	"github.com/solpraia/solpraia-go/internal/scenario"
	"github.com/solpraia/solpraia-go/internal/vu"
)

func main() {
	envFile := config.ResolveEnvFilePath(os.Args[1:])
	if envFile == "" {
		envFile = os.Getenv(config.EnvFileKey)
	}
	if err := config.Load(envFile); err != nil {
		fmt.Fprintf(os.Stderr, "env file: %v\n", err)
		os.Exit(2)
	}

	baseURL := flag.String("base-url", config.BaseURL(), "solpraia-rust origin (no trailing slash)")
	scenarioFlag := flag.String("scenario", config.Scenario(), "builtin name (smoke) or path to scenario .json")
	vus := flag.Int("vus", config.VUs(), "number of virtual users (goroutines)")
	duration := flag.Duration("duration", config.Duration(), "test duration")
	thinkMin := flag.Duration("think-min", config.ThinkMin(), "min pause between iterations per VU")
	thinkMax := flag.Duration("think-max", config.ThinkMax(), "max pause between iterations per VU")
	timeout := flag.Duration("timeout", config.HTTPTimeout(), "per-request HTTP timeout")
	flag.Parse()

	def, err := scenario.Resolve(*scenarioFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "scenario: %v\n", err)
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), *duration)
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()

	coll := metrics.NewCollector()
	start := time.Now()

	fmt.Printf("solpraia-load scenario=%s vus=%d duration=%s base-url=%s\n",
		def.Name, *vus, *duration, *baseURL)

	_ = vu.Run(ctx, *baseURL, def, vu.Options{
		VUs:         *vus,
		ThinkMin:    *thinkMin,
		ThinkMax:    *thinkMax,
		HTTPTimeout: *timeout,
	}, coll)

	elapsed := time.Since(start)
	summary := coll.Snapshot(elapsed)
	fmt.Println(summary.Format())

	if summary.Errors > 0 {
		os.Exit(1)
	}
}