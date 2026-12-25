package behavior

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/solpraia/solpraia-go/internal/agent"
	"github.com/solpraia/solpraia-go/internal/auth"
	"github.com/solpraia/solpraia-go/internal/client"
	"github.com/solpraia/solpraia-go/internal/config"
	"github.com/solpraia/solpraia-go/internal/agentlog"
	"github.com/solpraia/solpraia-go/internal/expect"
	"github.com/solpraia/solpraia-go/internal/metrics"
	"github.com/solpraia/solpraia-go/internal/registry"
)

// GuestSessionConfig wires one guest journey run.
type GuestSessionConfig struct {
	AgentID  int
	Client   *client.Client
	Log      *agentlog.Agent
	LoadLogs *agentlog.Registry
	Checker  *expect.Checker
	Identity agent.IdentityConfig
	Auth     auth.Config
	Registry *registry.Registry
	RNG      *rand.Rand
	Coll     *metrics.Collector
}

// RunGuestSession executes one planned guest journey (landing → branch).
func RunGuestSession(ctx context.Context, cfg GuestSessionConfig) {
	intent := PlanGuestIntent(cfg.RNG)
	id := agent.NewIdentity(cfg.AgentID, cfg.Identity)
	if cfg.Log != nil {
		cfg.Log.SessionStart(intentSummary(intent, id, cfg.Registry))
	}

	res, err := cfg.Client.Get("/")
	cfg.Checker.Assert(expect.Step{Label: "GET / (landing)", StatusCode: 200}, res, err)

	if !PauseLanding(ctx, cfg.RNG, cfg.Log) {
		return
	}

	switch intent.Branch {
	case BranchBounce:
		return
	case BranchStay:
		runStay(ctx, cfg)
	case BranchRegister:
		runRegister(ctx, cfg, intent.Register, 0)
	case BranchLogin:
		runLogin(ctx, cfg, intent.Login, 0)
	}
}

func runStay(ctx context.Context, cfg GuestSessionConfig) {
	rounds := config.Behavior().Stay.Rounds
	if rounds < 1 {
		rounds = 1
	}
	for i := 0; i < rounds; i++ {
		if ctx.Err() != nil {
			return
		}
		res, err := cfg.Client.Get("/api/v1/version")
		cfg.Checker.Assert(expect.Step{Label: "GET /api/v1/version", StatusCode: 200}, res, err)
		if !pauseStep(ctx, cfg.RNG, cfg.Log, "lendo informações do app") {
			return
		}
	}
}

const maxAuthRecoveryHops = 6

func runRegister(ctx context.Context, cfg GuestSessionConfig, plan RegisterPlan, recoveryHop int) {
	res, err := cfg.Client.Get("/register")
	if res.StatusCode == 404 {
		recordGuest(cfg.Checker, expect.Step{Label: "GET /register", StatusCode: 404}, res, err)
		return
	}
	cfg.Checker.Assert(expect.Step{Label: "GET /register", StatusCode: 200}, res, err)
	if !pauseStep(ctx, cfg.RNG, cfg.Log, "abrindo formulário de cadastro") {
		return
	}

	id := agent.NewIdentity(cfg.AgentID, cfg.Identity)
	flow := &auth.Flow{
		Client:         cfg.Client,
		Config:         cfg.Auth,
		Metrics:        nil,
		ActiveIdentity: id,
	}

	if plan.CollisionFirst && cfg.Registry != nil {
		collision := auth.PlanRegister(id, cfg.Identity, cfg.Registry, cfg.RNG, 1.0)
		if collision.Intentional {
			expectStatus := collisionExpectedStatus(collision, cfg.Registry)
			collide, collideErr := cfg.Client.PostJSON("/api/v1/auth/register", collision.Body)
			recordGuest(cfg.Checker, expect.Step{
				Label:      "registerAccount (collision)",
				StatusCode: expectStatus,
			}, collide, collideErr)
			if !pauseForm(ctx, cfg.RNG, cfg.Log, "corrigindo dados do formulário") {
				return
			}
		}
	}

	if !pauseForm(ctx, cfg.RNG, cfg.Log, "preenchendo cadastro") {
		return
	}

	body := map[string]string{
		"name":                  id.Name,
		"email":                 id.Email,
		"phone":                 id.Phone,
		"password":              cfg.Identity.Password,
		"password_confirmation": cfg.Identity.Password,
	}
	post, postErr := cfg.Client.PostJSON("/api/v1/auth/register", body)

	if post.StatusCode == 201 {
		recordGuest(cfg.Checker, expect.Step{Label: "registerAccount", StatusCode: 201}, post, postErr)
		if cfg.Registry != nil {
			cfg.Registry.Mark(id)
		}
		runRegisterVerification(ctx, cfg, flow, post.Body)
		return
	}

	if post.StatusCode == 422 {
		if auth.OwnAccountDuplicate(post.Body, id) {
			recordGuest(cfg.Checker, expect.Step{Label: "registerAccount (exists)", StatusCode: 422}, post, postErr)
			if cfg.Registry != nil {
				cfg.Registry.Mark(id)
			}
			runLogin(ctx, cfg, LoginPlan{WrongPassword: false}, recoveryHop+1)
			return
		}
		recordGuest(cfg.Checker, expect.Step{Label: "registerAccount (validation)", StatusCode: 422}, post, postErr)
		if cfg.Log != nil {
			cfg.Log.Doing("cadastro rejeitado (validação); não tentando login")
		}
		return
	}

	if post.StatusCode == 403 {
		recordGuest(cfg.Checker, expect.Step{Label: "registerAccount (limit)", StatusCode: 403}, post, postErr)
		runLogin(ctx, cfg, LoginPlan{WrongPassword: false}, recoveryHop+1)
		return
	}

	if post.StatusCode == 404 {
		recordGuest(cfg.Checker, expect.Step{Label: "registerAccount", StatusCode: 404}, post, postErr)
		return
	}

	recordGuest(cfg.Checker, expect.Step{Label: "registerAccount", StatusCode: 201}, post, postErr)
}

func runRegisterVerification(ctx context.Context, cfg GuestSessionConfig, flow *auth.Flow, registerBody []byte) {
	mode := cfg.Auth.RegisterVerification
	if mode == "" {
		mode = "full"
	}
	if mode == "skip" {
		return
	}
	if cfg.Auth.OTPLogPath == "" {
		msg := fmt.Sprintf(
			"cadastro 201 mas verificação %q não executada: defina SOLPRAIA_OTP_LOG_PATH (log do solpraia-rust com OTP)",
			mode,
		)
		if cfg.Log != nil {
			cfg.Log.Fail("postRegisterVerify", msg)
		}
		if cfg.Coll != nil {
			cfg.Coll.Record(0, 0, true)
		}
		return
	}

	redirect, err := auth.ParseRedirect(registerBody)
	if err != nil {
		if cfg.Log != nil {
			cfg.Log.Fail("postRegisterVerify", "resposta sem data.redirect: "+err.Error())
		}
		if cfg.Coll != nil {
			cfg.Coll.Record(0, 0, true)
		}
		return
	}
	if cfg.Log != nil {
		cfg.Log.Doing(fmt.Sprintf("pós-cadastro: redirect=%q verificação=%s", redirect, mode))
	}
	if !pauseStep(ctx, cfg.RNG, cfg.Log, "revisando próximo passo após cadastro") {
		return
	}

	flow.Metrics = cfg.Coll
	flow.HumanPause = guestHumanPause(cfg)
	verifyCtx, cancel := context.WithTimeout(ctx, 8*time.Minute)
	defer cancel()
	if err := flow.ContinueFromRedirect(verifyCtx, redirect); err != nil {
		handleVerifyError(cfg, err)
	}
}

func handleVerifyError(cfg GuestSessionConfig, err error) {
	if err == nil {
		return
	}
	if errors.Is(err, context.Canceled) && cfg.LoadLogs != nil {
		if reason := cfg.LoadLogs.AbortReason(); reason != "" {
			if cfg.LoadLogs.AbortOriginAgent() != cfg.AgentID && cfg.Log != nil {
				cfg.Log.Interrupted(reason)
			}
			return
		}
	}
	if cfg.Log != nil {
		cfg.Log.Fail("postRegisterVerify", err.Error())
	}
	if cfg.Coll != nil {
		cfg.Coll.Record(0, 0, true)
	}
}

func runLogin(ctx context.Context, cfg GuestSessionConfig, plan LoginPlan, recoveryHop int) {
	res, err := cfg.Client.Get("/login")
	cfg.Checker.Assert(expect.Step{Label: "GET /login", StatusCode: 200}, res, err)
	if !pauseStep(ctx, cfg.RNG, cfg.Log, "abrindo tela de login") {
		return
	}
	if !pauseForm(ctx, cfg.RNG, cfg.Log, "digitando e-mail e senha") {
		return
	}

	id := agent.NewIdentity(cfg.AgentID, cfg.Identity)
	password := cfg.Identity.Password
	expectStatus := loginExpectedStatus(plan, id, cfg.Registry)
	if plan.WrongPassword {
		password = password + "-wrong"
		expectStatus = 422
	}

	post, postErr := cfg.Client.PostJSON("/api/v1/auth/login", map[string]string{
		"email":    id.Email,
		"password": password,
	})
	matched := recordGuest(cfg.Checker, expect.Step{Label: "loginWithPassword", StatusCode: expectStatus}, post, postErr)

	if post.StatusCode == 200 || post.StatusCode == 201 {
		if cfg.Registry != nil {
			cfg.Registry.Mark(id)
		}
		flow := &auth.Flow{
			Client:         cfg.Client,
			Config:         cfg.Auth,
			Metrics:        cfg.Coll,
			ActiveIdentity: id,
		}
		runLoginAfterSuccess(ctx, cfg, flow, post.Body)
		return
	}

	if !plan.WrongPassword && !matched && recoveryHop < maxAuthRecoveryHops {
		if cfg.Log != nil {
			cfg.Log.Doing(fmt.Sprintf("login fora do plano (hop %d/%d); tentando cadastro", recoveryHop+1, maxAuthRecoveryHops))
		}
		runRegister(ctx, cfg, RegisterPlan{}, recoveryHop+1)
	}
}

func guestHumanPause(cfg GuestSessionConfig) auth.HumanPause {
	return func(ctx context.Context, form bool, label string) bool {
		if form {
			return pauseForm(ctx, cfg.RNG, cfg.Log, label)
		}
		return pauseStep(ctx, cfg.RNG, cfg.Log, label)
	}
}

func runLoginAfterSuccess(ctx context.Context, cfg GuestSessionConfig, flow *auth.Flow, body []byte) {
	switch config.LoginAfterSuccess() {
	case "gates", "me":
	default:
		return
	}
	if cfg.Auth.OTPLogPath == "" {
		if cfg.Log != nil {
			cfg.Log.Fail("loginAfterSuccess", "SOLPRAIA_OTP_LOG_PATH required for after_success gates/me")
		}
		return
	}
	redirect, err := auth.ParseRedirect(body)
	if err != nil {
		if cfg.Log != nil {
			cfg.Log.Fail("loginAfterSuccess", err.Error())
		}
		return
	}
	flow.Metrics = cfg.Coll
	flow.HumanPause = guestHumanPause(cfg)
	verifyCtx, cancel := context.WithTimeout(ctx, 8*time.Minute)
	defer cancel()
	if err := flow.ContinueFromRedirect(verifyCtx, redirect); err != nil {
		handleVerifyError(GuestSessionConfig{AgentID: cfg.AgentID, Log: cfg.Log, LoadLogs: cfg.LoadLogs, Coll: cfg.Coll}, err)
		return
	}
	if config.LoginAfterSuccess() != "me" {
		return
	}
	res, err := cfg.Client.Get("/api/v1/auth/me")
	cfg.Checker.Assert(expect.Step{Label: "getAuthMe", StatusCode: 200}, res, err)
}

func recordGuest(chk *expect.Checker, step expect.Step, res client.Result, err error) bool {
	return chk.Assert(step, res, err)
}

func intentSummary(intent GuestIntent, id agent.Identity, reg *registry.Registry) string {
	switch intent.Branch {
	case BranchBounce:
		return "plano: bounce (sair após landing)"
	case BranchStay:
		return "plano: ficar na landing / version"
	case BranchRegister:
		return fmt.Sprintf("plano: cadastro (colisão primeiro=%v)", intent.Register.CollisionFirst)
	case BranchLogin:
		return fmt.Sprintf(
			"plano: login (conta conhecida=%v, senha errada=%v, esperado HTTP %d)",
			reg != nil && reg.HasAccount(id),
			intent.Login.WrongPassword,
			loginExpectedStatus(intent.Login, id, reg),
		)
	default:
		return "plano: guest"
	}
}

func endSingleSession(log *agentlog.Agent, loadLogs *agentlog.Registry) {
	if log == nil {
		return
	}
	st := log.Snapshot()
	if st.LastFatal != "" {
		log.SessionEnd("encerrado com erro: " + st.LastFatal)
		return
	}
	if st.Alerts > 0 && st.Errors == 0 {
		log.SessionEnd(fmt.Sprintf("perfil single-session: jornada encerrada com %d alerta(s) de contrato (sem fail-fast)", st.Alerts))
		return
	}
	if loadLogs != nil {
		if reason := loadLogs.AbortReason(); reason != "" {
			if loadLogs.AbortOriginAgent() == log.ID {
				log.SessionEnd("fail-fast disparado por este agente")
			} else {
				log.Interrupted(reason)
			}
			return
		}
	}
	log.SessionEnd("perfil single-session: jornada concluída, encerrando agente")
}

func RunGuestLoop(ctx context.Context, agentID int, baseURL string, timeout time.Duration, identity agent.IdentityConfig, authCfg auth.Config, reg *registry.Registry, rng *rand.Rand, coll *metrics.Collector, logs *agentlog.Registry) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		c, err := client.New(baseURL, timeout)
		if err != nil {
			coll.Record(0, 0, true)
			if log := logs.For(agentID); log != nil {
				log.Fail("http client", err.Error())
			}
			return
		}

		authCfg.Identity = identity
		log := logs.For(agentID)
		RunGuestSession(ctx, GuestSessionConfig{
			AgentID:  agentID,
			Log:      log,
			LoadLogs: logs,
			Client:   c,
			Checker:  &expect.Checker{Log: log, Coll: coll},
			Identity: identity,
			Auth:     authCfg,
			Registry: reg,
			RNG:      rng,
			Coll:     coll,
		})

		if config.BehaviorSingleSession() {
			endSingleSession(log, logs)
			return
		}

		if !pauseSessionGap(ctx, rng, log) {
			return
		}
	}
}