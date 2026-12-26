package funnel

import (
	"fmt"
	"os"
	"strings"

	"github.com/GilbertoCappucci/solpraia-go/internal/apitest"
	"github.com/GilbertoCappucci/solpraia-go/internal/catalog"
	"github.com/GilbertoCappucci/solpraia-go/internal/envsubst"
)

// Snapshot une bootstrap do servidor + sugestão do funnel.json.
type Snapshot struct {
	Bootstrap *Bootstrap
	Step      Step
	HasStep   bool
}

// FetchBootstrap chama resolveAuthBootstrap e parseia resposta.
func FetchBootstrap(
	cfg apitest.Config,
	contract map[string]catalog.Operation,
	usageCat *catalog.UsageCatalog,
	bootstrapOpID string,
) (*Snapshot, *apitest.Result, error) {
	op, ok := contract[bootstrapOpID]
	if !ok {
		return nil, nil, fmt.Errorf("operationId %q não está no contrato", bootstrapOpID)
	}
	usage, has := usageCat.Get(bootstrapOpID)
	if !has {
		usage = catalog.UsageOperation{ExpectStatus: 200}
	}
	res, err := apitest.RunOne(cfg, op, usage)
	if err != nil {
		return nil, nil, err
	}
	if !res.Passed {
		return nil, res, nil
	}
	b, err := ParseBootstrap(res.ResponseBody)
	if err != nil {
		return nil, res, err
	}
	return &Snapshot{Bootstrap: b}, res, nil
}

// Enrich preenche Step a partir do catálogo de funnel.
func Enrich(snap *Snapshot, funnelCat *Catalog) {
	if snap == nil || snap.Bootstrap == nil {
		return
	}
	step, ok := funnelCat.StepFor(snap.Bootstrap.NextAction)
	snap.Step = step
	snap.HasStep = ok
}

// RunAuto avança o funil: bootstrap → auto_run → … até terminal ou bloqueio.
// timing opcional: pausas entre passos e retries de resend OTP (simulate run).
func RunAuto(
	cfg *apitest.Config,
	contract map[string]catalog.Operation,
	usageCat *catalog.UsageCatalog,
	funnelCat *Catalog,
	maxSteps int,
	verbose bool,
	stopAfter string,
	timing *Timing,
) error {
	if cfg == nil {
		return fmt.Errorf("config ausente")
	}
	if maxSteps < 1 {
		maxSteps = 1
	}
	bootstrapID := funnelCat.BootstrapOperation
	var prevAction string
	var lastWasReadOnly bool

	for stepNum := 1; stepNum <= maxSteps; stepNum++ {
		snap, bootRes, err := FetchBootstrap(*cfg, contract, usageCat, bootstrapID)
		if err != nil {
			return err
		}
		if !bootRes.Passed {
			apitest.PrintHuman(bootRes)
			return fmt.Errorf("bootstrap HTTP %d", bootRes.GotStatus)
		}
		Enrich(snap, funnelCat)
		if stepNum > 1 && lastWasReadOnly && snap.Bootstrap.NextAction == prevAction {
			return blocked(snap, "auto_run anterior foi leitura (GET) e next_action não mudou — configure mutação em usage.json")
		}
		PrintState(stepNum, snap, verbose)

		if shouldStopForScenario(snap.Bootstrap.NextAction, stopAfter) {
			fmt.Printf("\n[simulate] cenário stop_after=%q (next_action=%s redirect=%s)\n",
				stopAfter, snap.Bootstrap.NextAction, snap.Bootstrap.Redirect)
			return nil
		}

		if snap.Step.Terminal || snap.Bootstrap.NextAction == "app" {
			fmt.Printf("\n[simulate] destino %q (%s)\n", snap.Bootstrap.Redirect, snap.Bootstrap.NextAction)
			return nil
		}
		if !snap.HasStep {
			return fmt.Errorf("next_action %q sem entrada em catalog/funnel.json", snap.Bootstrap.NextAction)
		}
		autoID := strings.TrimSpace(snap.Step.AutoRun)
		if w := WriteOperationID(snap); w != "" {
			autoID = w
		}
		if autoID == "" {
			return blocked(snap, "sem auto_run neste passo")
		}
		op, ok := contract[autoID]
		if !ok {
			return fmt.Errorf("auto_run %q não está no contrato", autoID)
		}
		usage, has := usageCat.Get(autoID)
		if !has {
			usage = catalog.UsageOperation{}
		}
		if timing != nil {
			label := fmt.Sprintf("passo %d antes de %s (next_action=%s)", stepNum, autoID, snap.Bootstrap.NextAction)
			timing.sleepStepThink(label)
		}
		if err := runBootstrapBillingRead(cfg, contract, usageCat, snap, verbose); err != nil {
			return err
		}
		otpAttempts := 1
		if timing != nil {
			otpAttempts = timing.otpAttempts()
		}
		for otpTry := 1; otpTry <= otpAttempts; otpTry++ {
			if _, err := EnsureOTPCode(cfg, contract, usageCat, snap, autoID, usage, timing, verbose); err != nil {
				return err
			}
			if err := canAutoRun(op, usage, &cfg.Substitutor); err != nil {
				return blocked(snap, err.Error())
			}
			prevAction = snap.Bootstrap.NextAction
			lastWasReadOnly = strings.EqualFold(op.Method, "GET")
			runRes, err := apitest.RunOne(*cfg, op, usage)
			if err != nil {
				return err
			}
			apitest.PrintHuman(runRes)
			if runRes.Passed {
				AbsorbDebugCode(cfg, runRes.ResponseBody, verbose)
				break
			}
			if !usageNeedsCode(usage) || otpTry >= otpAttempts {
				return fmt.Errorf("%s HTTP %d", autoID, runRes.GotStatus)
			}
			if verbose {
				fmt.Fprintf(os.Stderr, "[simulate] verify falhou — novo resend (%d/%d)\n", otpTry, otpAttempts)
			}
			ClearOTPCode(cfg)
		}
	}
	return fmt.Errorf("simulate: atingiu -max-steps=%d sem chegar em app", maxSteps)
}

func shouldStopForScenario(nextAction, stopAfter string) bool {
	stopAfter = strings.TrimSpace(stopAfter)
	if stopAfter == "" || stopAfter == "app" {
		return false
	}
	return nextAction == stopAfter
}

func canAutoRun(op catalog.Operation, usage catalog.UsageOperation, sub *envsubst.Substitutor) error {
	if usage.Skip {
		return fmt.Errorf("usage.json marca %s com skip=true", op.OperationID)
	}
	if op.RequiresJSONBody() && len(usage.Body) == 0 {
		return fmt.Errorf("falta body em catalog/usage.json ou -body para %s", op.OperationID)
	}
	if usageNeedsCode(usage) && !substHasCode(sub) {
		return fmt.Errorf("falta ${code} — reveal OTP no Rust ou -var code=… (2FA TOTP não usa resend)")
	}
	if len(usage.Path) > 0 {
		for k, v := range usage.Path {
			resolved := sub.String(v)
			if strings.TrimSpace(resolved) == "" || strings.Contains(resolved, "${") {
				return fmt.Errorf("falta -var para usage.path.%s em %s", k, op.OperationID)
			}
		}
	}
	if len(usage.Body) > 0 {
		missing := sub.MissingVars(string(usage.Body))
		if len(missing) > 0 {
			return fmt.Errorf("parâmetros ausentes em %s: %s", op.OperationID, strings.Join(missing, ", "))
		}
	}
	return nil
}

func blocked(snap *Snapshot, reason string) error {
	fmt.Printf("\n[simulate] pausa: %s\n", reason)
	printHints(snap)
	return fmt.Errorf("simulate bloqueado: %s", reason)
}

// PrintState exibe bootstrap + sugestões (teste/diagnóstico e simulate).
func PrintState(stepNum int, snap *Snapshot, verbose bool) {
	b := snap.Bootstrap
	fmt.Printf("[simulate] passo %d — bootstrap\n", stepNum)
	fmt.Printf("  auth_state: %s\n", b.AuthState)
	fmt.Printf("  next_action: %s\n", b.NextAction)
	fmt.Printf("  redirect: %s\n", b.Redirect)
	if verbose {
		fmt.Printf("  registration_enabled: %v\n", b.RegistrationEnabled)
		if b.TwoFactor || b.PhoneOTPRequired {
			fmt.Printf("  login_challenge: two_factor=%v phone_otp=%v\n", b.TwoFactor, b.PhoneOTPRequired)
		}
		if b.User != nil {
			fmt.Printf("  user: %s <%s>\n", b.User.Name, b.User.Email)
		}
	}
	if b.Billing != nil {
		fmt.Printf("  billing.step: %s\n", b.Billing.Step)
		if b.Billing.Read != nil {
			fmt.Printf("  billing.read: %s %s\n", b.Billing.Read.Method, b.Billing.Read.OperationID)
		}
		if b.Billing.Write != nil {
			fmt.Printf("  billing.write: %s %s\n", b.Billing.Write.Method, b.Billing.Write.OperationID)
		}
		if b.Billing.Checkout != nil && b.Billing.Checkout.PlanPaymentID > 0 {
			fmt.Printf("  billing.checkout: plan_payment_id=%d simulate=%v\n",
				b.Billing.Checkout.PlanPaymentID, b.Billing.Checkout.PaymentSimulate)
		}
	}
	if snap.HasStep && snap.Step.Summary != "" {
		fmt.Printf("  resumo: %s\n", snap.Step.Summary)
	}
	printHints(snap)
}

func printHints(snap *Snapshot) {
	if !snap.HasStep {
		fmt.Println("  sugestão: (sem mapa funnel para este next_action)")
		return
	}
	if snap.Step.Terminal {
		fmt.Println("  sugestão: terminal — nenhuma API obrigatória")
		return
	}
	if snap.Step.AutoRun != "" {
		fmt.Printf("  auto_run: %s\n", snap.Step.AutoRun)
	}
	var ids []string
	for _, ref := range snap.Step.Operations {
		if ref.ID == "" {
			continue
		}
		line := ref.ID
		if ref.Note != "" {
			line += " — " + ref.Note
		}
		ids = append(ids, line)
	}
	if len(ids) > 0 {
		fmt.Println("  operations:")
		for _, line := range ids {
			fmt.Printf("    - %s\n", line)
		}
	}
}