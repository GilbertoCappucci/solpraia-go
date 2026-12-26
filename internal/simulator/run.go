package simulator

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strings"
	"time"

	"github.com/GilbertoCappucci/solpraia-go/internal/apitest"
	"github.com/GilbertoCappucci/solpraia-go/internal/catalog"
	"github.com/GilbertoCappucci/solpraia-go/internal/envsubst"
	"github.com/GilbertoCappucci/solpraia-go/internal/funnel"
)

// RunOpts execução HTTP contra solpraia-rust.
type RunOpts struct {
	BaseURL  string
	MaxSteps int
	Verbose  bool
	DryRun   bool
	BatchID  string
	Seed     int64 // 0 = runtime aleatório; >0 opcional para repetir jitter de personalidade
	Password string
	Count    int
}

// RunBatch gera o lote na hora e executa cada humano (register/login + funnel).
func RunBatch(
	simCat *Catalog,
	contract map[string]catalog.Operation,
	usageCat *catalog.UsageCatalog,
	funnelCat *funnel.Catalog,
	opts RunOpts,
) (ok, fail int, err error) {
	if opts.Count < 1 {
		return 0, 0, fmt.Errorf("count deve ser >= 1")
	}
	if opts.MaxSteps < 1 {
		opts.MaxSteps = 12
	}
	agents, batchMeta, err := GenerateBatch(simCat, opts.Count, opts.BatchID, opts.Seed, opts.Password)
	if err != nil {
		return 0, 0, err
	}
	if !opts.DryRun {
		printBatchBanner(batchMeta)
	}
	base := strings.TrimRight(opts.BaseURL, "/")
	if base == "" {
		base = "http://127.0.0.1:8002"
	}

	for _, agent := range agents {
		fmt.Printf("=== agente %s ===\n", agent.Meta.AgentID)
		if opts.DryRun {
			printAgentSummary(agent)
			ok++
			continue
		}
		runErr := RunAgent(agent, contract, usageCat, funnelCat, base, opts.MaxSteps, opts.Verbose)
		if runErr != nil {
			fmt.Fprintf(os.Stderr, "falha %s: %v\n", agent.Meta.AgentID, runErr)
			fail++
			continue
		}
		ok++
		fmt.Println()
	}
	return ok, fail, nil
}

// RunAgent um humano: entrada (register/login) + funnel -auto com stop do cenário.
func RunAgent(
	agent *HumanAgent,
	contract map[string]catalog.Operation,
	usageCat *catalog.UsageCatalog,
	funnelCat *funnel.Catalog,
	baseURL string,
	maxSteps int,
	verbose bool,
) error {
	if agent == nil {
		return fmt.Errorf("agente ausente")
	}
	if agent.Personality.Role == RoleGuest {
		return fmt.Errorf("role guest ainda sem cenário público — use admin/staff/customer")
	}
	if d := agent.Personality.StartDelayMS; d > 0 {
		funnel.Pause("entrada na fila (start_delay)", time.Duration(d)*time.Millisecond)
	}
	if d := agent.Behavior.AuthThinkMS; d > 0 {
		authLabel := "antes do cadastro"
		if agent.AuthPath == AuthPathLoginExisting {
			authLabel = "antes do login"
		}
		funnel.Pause(authLabel+" (auth_think)", time.Duration(d)*time.Millisecond)
	}
	cfg, err := newAgentHTTPConfig(baseURL, agent, verbose)
	if err != nil {
		return err
	}

	switch agent.AuthPath {
	case AuthPathRegisterNew:
		if err := postRegister(&cfg, contract, agent, verbose); err != nil {
			return err
		}
	case AuthPathLoginExisting:
		if err := postLogin(&cfg, contract, agent, verbose); err != nil {
			if verbose {
				fmt.Fprintf(os.Stderr, "[simulate] login falhou (%v) — tentando register\n", err)
			}
			if err2 := postRegister(&cfg, contract, agent, verbose); err2 != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("auth_path desconhecido: %q", agent.AuthPath)
	}

	if d := agent.Behavior.ThinkDelayMS; d > 0 {
		funnel.Pause("antes do funil (pós-auth)", time.Duration(d)*time.Millisecond)
	}

	return funnel.RunAuto(&cfg, contract, usageCat, funnelCat, maxSteps, verbose, agent.Scenario.StopAfter, FunnelTiming(agent))
}

func newAgentHTTPConfig(baseURL string, agent *HumanAgent, verbose bool) (apitest.Config, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return apitest.Config{}, err
	}
	timeout := 45 * time.Second
	vars := agent.SubstVars()
	return apitest.Config{
		BaseURL:     strings.TrimRight(baseURL, "/"),
		Substitutor: envsubst.Substitutor{Vars: vars},
		Timeout:     timeout,
		Verbose:     verbose,
		HTTPClient: &http.Client{
			Timeout: timeout,
			Jar:     jar,
		},
	}, nil
}

func postRegister(cfg *apitest.Config, contract map[string]catalog.Operation, agent *HumanAgent, verbose bool) error {
	op, ok := contract["registerAccount"]
	if !ok {
		return fmt.Errorf("registerAccount ausente no contrato")
	}
	body, err := json.Marshal(agent.RegisterBody())
	if err != nil {
		return err
	}
	usage := catalog.UsageOperation{ExpectStatus: 201, Body: body}
	res, err := apitest.RunOne(*cfg, op, usage)
	if err != nil {
		return err
	}
	if verbose || !res.Passed {
		apitest.PrintHuman(res)
	}
	if !res.Passed {
		return fmt.Errorf("registerAccount HTTP %d", res.GotStatus)
	}
	funnel.AbsorbDebugCode(cfg, res.ResponseBody, verbose)
	return nil
}

func postLogin(cfg *apitest.Config, contract map[string]catalog.Operation, agent *HumanAgent, verbose bool) error {
	op, ok := contract["loginWithPassword"]
	if !ok {
		return fmt.Errorf("loginWithPassword ausente no contrato")
	}
	body, err := json.Marshal(agent.LoginBody())
	if err != nil {
		return err
	}
	usage := catalog.UsageOperation{ExpectStatus: 200, Body: body}
	res, err := apitest.RunOne(*cfg, op, usage)
	if err != nil {
		return err
	}
	if verbose || !res.Passed {
		apitest.PrintHuman(res)
	}
	if !res.Passed {
		return fmt.Errorf("loginWithPassword HTTP %d", res.GotStatus)
	}
	funnel.AbsorbDebugCode(cfg, res.ResponseBody, verbose)
	return nil
}

func printBatchBanner(m BatchMeta) {
	fmt.Printf("[simulate] lote runtime n=%d batch=%q identity=%s\n", m.Count, m.BatchID, m.IdentityMode)
	if m.Replayable {
		fmt.Printf("[simulate] jitter reproduzível (-seed); contas indexed vêm do índice 1..n\n")
	} else {
		fmt.Printf("[simulate] jitter aleatório desta execução (sem -seed)\n")
	}
}

func printAgentSummary(agent *HumanAgent) {
	fmt.Printf("  role: %s | nome: %s <%s>\n", agent.Personality.Role, agent.Identity.DisplayName, agent.Credentials.Email)
	fmt.Printf("  auth_path: %s | stop: %s | pace: %.2f start: %dms auth_think: %dms funnel_think: ~%d–%dms\n",
		agent.AuthPath, agent.Scenario.StopAfter, agent.Personality.Pace, agent.Personality.StartDelayMS,
		agent.Behavior.AuthThinkMS, agent.Personality.FunnelThinkMinMS, agent.Personality.FunnelThinkMaxMS)
}