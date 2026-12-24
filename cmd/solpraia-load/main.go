package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/solpraia/solpraia-go/internal/agentlog"
	"github.com/solpraia/solpraia-go/internal/auth"
	"github.com/solpraia/solpraia-go/internal/config"
	"github.com/solpraia/solpraia-go/internal/metrics"
	"github.com/solpraia/solpraia-go/internal/scenario"
	"github.com/solpraia/solpraia-go/internal/simdb"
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

	agentsConfigPath := os.Getenv(config.AgentsConfigKey)
	if agentsConfigPath == "" {
		agentsConfigPath = config.DefaultAgentsConfig
	}
	if err := config.LoadAgentsFile(agentsConfigPath); err != nil {
		fmt.Fprintf(os.Stderr, "agents config: %v\n", err)
		os.Exit(2)
	}

	behaviorPath := os.Getenv(config.BehaviorConfigKey)
	if behaviorPath == "" {
		behaviorPath = config.DefaultBehaviorConfig
	}
	if err := config.LoadBehaviorFile(behaviorPath); err != nil {
		fmt.Fprintf(os.Stderr, "behavior config: %v\n", err)
		os.Exit(2)
	}

	baseURL := flag.String("base-url", config.BaseURL(), "solpraia-rust origin (no trailing slash)")
	scenarioFlag := flag.String("scenario", config.Scenario(), "smoke | journey_guest | auth_session | auth_bearer | scenario .json")
	vus := flag.Int("vus", config.VUs(), "number of virtual users (goroutines)")
	duration := flag.Duration("duration", config.Duration(), "test duration")
	thinkMin := flag.Duration("think-min", config.ThinkMinFromSources(), "min pause between iterations per VU")
	thinkMax := flag.Duration("think-max", config.ThinkMaxFromSources(), "max pause between iterations per VU")
	timeout := flag.Duration("timeout", config.HTTPTimeout(), "per-request HTTP timeout")
	agentsFlag := flag.String("agents-config", agentsConfigPath, "JSON file: role, personality, register, identity")
	skipDBReset := flag.Bool("skip-simulator-reset", false, "do not migrate:fresh+seed core on solpraia_rust_simulator")
	flag.Parse()

	if *agentsFlag != agentsConfigPath {
		if err := config.LoadAgentsFile(*agentsFlag); err != nil {
			fmt.Fprintf(os.Stderr, "agents config: %v\n", err)
			os.Exit(2)
		}
	}

	def, err := scenario.Resolve(*scenarioFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "scenario: %v\n", err)
		os.Exit(2)
	}

	if config.ResetSimulatorOnStart() && !*skipDBReset {
		prepCtx, prepCancel := context.WithTimeout(context.Background(), simdb.DefaultPrepareTimeout)
		defer prepCancel()
		rustRoot := config.RustProjectRoot()
		if rustRoot == "" {
			rustRoot = simdb.ResolveRustRoot()
		}
		err := simdb.Prepare(prepCtx, simdb.Config{
			RustRoot:     rustRoot,
			DatabaseURL:  config.DatabaseURL(),
			SimulatorURL: config.SimulatorDatabaseURL(),
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "simulator db: %v\n", err)
			os.Exit(2)
		}
	}

	if def.Kind == scenario.KindAuthSession || def.Kind == scenario.KindAuthBearer {
		if !config.AgentRole().RequiresAuth() {
			fmt.Fprintf(os.Stderr, "auth scenarios require role admin, staff, or customer in config/agents.json (guest is not logged in)\n")
			os.Exit(2)
		}
		if config.OTPLogPath() == "" {
			fmt.Fprintf(os.Stderr, "auth scenarios require SOLPRAIA_OTP_LOG_PATH (dev log with mail/SMS OTP). See docs/agent-personalities.md\n")
			os.Exit(2)
		}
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
	logs := agentlog.NewRegistry(*vus)
	runLogPath := config.RunLogPath()
	if err := logs.SetRunLog(runLogPath); err != nil {
		fmt.Fprintf(os.Stderr, "run log %s: %v\n", runLogPath, err)
		os.Exit(2)
	}
	defer logs.CloseRunLog()

	start := time.Now()
	agentIdentity := config.AgentIdentityConfig()
	ramp := config.RampSpreadFromSources()

	header := fmt.Sprintf("solpraia-load scenario=%s kind=%s vus=%d duration=%s base-url=%s",
		def.Name, def.Kind, *vus, *duration, *baseURL)
	fmt.Println(header)
	fmt.Printf("logs: stdout/stderr na tela; transcript fixo em %s\n", runLogPath)
	logs.WriteRunHeader(header)

	_ = vu.Run(ctx, vu.RunConfig{
		BaseURL:  *baseURL,
		Scenario: def,
		Opts: vu.Options{
			VUs:         *vus,
			ThinkMin:    *thinkMin,
			ThinkMax:    *thinkMax,
			HTTPTimeout: *timeout,
		},
		Coll: coll,
		Identity: agentIdentity,
		Auth: auth.Config{
			Password:            agentIdentity.Password,
			Identity:            agentIdentity,
			OTPLogPath:          config.OTPLogPath(),
			CollisionRate:       config.RegisterCollisionRateFromSources(),
			MaxRegisterAttempts: config.RegisterMaxAttempts(),
		},
		Ramp:                ramp,
		PersonalityDefaults: config.AgentDefaults(*thinkMin, *thinkMax, ramp),
		Logs:                logs,
	})

	elapsed := time.Since(start)
	summary := coll.Snapshot(elapsed)
	metricsBlock := summary.Format()
	totals := logs.Totals()

	logs.PrintGlobalSummary(os.Stdout, metricsBlock)
	logs.PrintPerAgentSummary(os.Stdout)
	logs.WriteFinalReport(metricsBlock)

	if summary.Errors > 0 || totals.Alerts > 0 {
		fmt.Fprintf(os.Stderr, "encerrado com errors=%d alerts=%d (ver %s)\n",
			summary.Errors, totals.Alerts, runLogPath)
		os.Exit(1)
	}
}