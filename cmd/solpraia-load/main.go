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
	"github.com/solpraia/solpraia-go/internal/runcontrol"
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

	agentsConfigPath := os.Getenv(config.AgentsConfigKey)
	if agentsConfigPath == "" {
		agentsConfigPath = config.DefaultAgentsConfig
	}
	if err := config.LoadAgentsFile(agentsConfigPath); err != nil {
		fmt.Fprintf(os.Stderr, "agents config: %v\n", err)
		os.Exit(2)
	}

	behaviorConfigPath := config.BehaviorConfigPath()

	baseURL := flag.String("base-url", config.BaseURL(), "solpraia-rust origin (no trailing slash)")
	scenarioFlag := flag.String("scenario", config.Scenario(), "smoke | journey_guest | auth_session | auth_bearer | scenario .json")
	vus := flag.Int("vus", config.VUs(), "number of virtual users (goroutines)")
	duration := flag.Duration("duration", config.Duration(), "test duration")
	thinkMin := flag.Duration("think-min", config.ThinkMinFromSources(), "min pause between iterations per VU")
	thinkMax := flag.Duration("think-max", config.ThinkMaxFromSources(), "max pause between iterations per VU")
	timeout := flag.Duration("timeout", config.HTTPTimeout(), "per-request HTTP timeout")
	agentsFlag := flag.String("agents-config", agentsConfigPath, "JSON file: role, personality, register, identity")
	behaviorFlag := flag.String("behavior-config", behaviorConfigPath, "JSON file: journey_guest weights (landing, register, login)")
	flag.Parse()

	if *agentsFlag != agentsConfigPath {
		if err := config.LoadAgentsFile(*agentsFlag); err != nil {
			fmt.Fprintf(os.Stderr, "agents config: %v\n", err)
			os.Exit(2)
		}
	}

	if err := config.LoadBehaviorFile(*behaviorFlag); err != nil {
		fmt.Fprintf(os.Stderr, "behavior config: %v\n", err)
		os.Exit(2)
	}

	def, err := scenario.Resolve(*scenarioFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "scenario: %v\n", err)
		os.Exit(2)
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

	abort := runcontrol.New(ctx)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()

	coll := metrics.NewCollector()
	logs := agentlog.NewRegistry(*vus)
	logs.SetAbortController(func(_ int, reason string) {
		abort.Abort(reason)
	})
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

	_ = vu.Run(abort.Context(), vu.RunConfig{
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
			Password:             agentIdentity.Password,
			Identity:             agentIdentity,
			OTPLogPath:           config.OTPLogPath(),
			CollisionRate:        config.RegisterCollisionRateFromSources(),
			MaxRegisterAttempts:  config.RegisterMaxAttempts(),
			RegisterVerification: config.RegisterVerificationMode(),
		},
		Ramp:                ramp,
		PersonalityDefaults: config.AgentDefaults(*thinkMin, *thinkMax, ramp),
		Logs:                logs,
		Abort:               abort,
	})

	elapsed := time.Since(start)
	summary := coll.Snapshot(elapsed)
	metricsBlock := summary.Format()
	totals := logs.Totals()

	logs.PrintGlobalSummary(os.Stdout, metricsBlock)
	logs.PrintPerAgentSummary(os.Stdout)
	logs.WriteFinalReport(metricsBlock)

	if reason := logs.AbortReason(); reason != "" {
		fmt.Fprintf(os.Stderr,
			"encerrado por fail-fast — agente %d: %s\n(transcript completo: %s)\n",
			logs.AbortOriginAgent(), reason, runLogPath,
		)
		os.Exit(1)
	}
	if totals.Errors > 0 {
		fmt.Fprintf(os.Stderr, "encerrado com falhas fatais (agent errors=%d, métrica requests com falha=%d; ver %s)\n",
			totals.Errors, summary.Errors, runLogPath)
		os.Exit(1)
	}
	if totals.Alerts > 0 {
		fmt.Fprintf(os.Stderr, "avisos: alerts=%d (contrato HTTP fora do plano, agentes tentaram recuperar; ver %s)\n",
			totals.Alerts, runLogPath)
	}
}