package funnel

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/GilbertoCappucci/solpraia-go/internal/apitest"
	"github.com/GilbertoCappucci/solpraia-go/internal/catalog"
)

// ResendOutcome status + debug_code de endpoints de reenvio OTP.
type ResendOutcome struct {
	Status    string
	DebugCode string
	Throttled bool
}

// ParseResendOutcome lê data.status e data.debug_code (RedirectData no solpraia-rust).
func ParseResendOutcome(body []byte) ResendOutcome {
	body = []byte(strings.TrimSpace(string(body)))
	var out ResendOutcome
	if len(body) == 0 {
		return out
	}
	var env struct {
		Data struct {
			Status    string  `json:"status"`
			DebugCode *string `json:"debug_code"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return out
	}
	out.Status = strings.TrimSpace(env.Data.Status)
	if env.Data.DebugCode != nil {
		out.DebugCode = strings.TrimSpace(*env.Data.DebugCode)
	}
	out.Throttled = strings.Contains(out.Status, "throttled")
	return out
}

func runResendOnce(
	cfg *apitest.Config,
	contract map[string]catalog.Operation,
	resendID string,
	resendUsage catalog.UsageOperation,
	verbose bool,
) (*apitest.Result, ResendOutcome, error) {
	op, ok := contract[resendID]
	if !ok {
		return nil, ResendOutcome{}, fmt.Errorf("resend %q não está no contrato", resendID)
	}
	if verbose {
		fmt.Fprintf(os.Stderr, "[simulate] OTP: POST %s\n", resendID)
	}
	res, err := apitest.RunOne(*cfg, op, resendUsage)
	if err != nil {
		return nil, ResendOutcome{}, err
	}
	if verbose || !res.Passed {
		apitest.PrintHuman(res)
	}
	outcome := ParseResendOutcome(res.ResponseBody)
	if !res.Passed && outcome.Status == "" {
		return res, outcome, fmt.Errorf("%s HTTP %d", resendID, res.GotStatus)
	}
	return res, outcome, nil
}

func absorbResendCode(cfg *apitest.Config, outcome ResendOutcome, verbose bool) bool {
	if outcome.DebugCode == "" {
		return false
	}
	cfg.SetSubstVar("code", outcome.DebugCode)
	if verbose {
		fmt.Fprintf(os.Stderr, "[simulate] debug_code capturado → ${code}\n")
	}
	return true
}

func waitResendCooldown(resendID string, timing *Timing, verbose bool) {
	if timing == nil || !timing.ResendCooldownRespect {
		return
	}
	sec := timing.cooldownSecForResend(resendID)
	if sec <= 0 {
		return
	}
	if verbose {
		fmt.Fprintf(os.Stderr, "[simulate] OTP: cooldown %ds (%s throttled)\n", sec, resendID)
	}
	time.Sleep(time.Duration(sec) * time.Second)
}