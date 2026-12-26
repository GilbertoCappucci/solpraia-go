package funnel

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/GilbertoCappucci/solpraia-go/internal/apitest"
	"github.com/GilbertoCappucci/solpraia-go/internal/catalog"
	"github.com/GilbertoCappucci/solpraia-go/internal/envsubst"
)

// ParseDebugCode lê data.debug_code (dev/staging com reveal no solpraia-rust).
func ParseDebugCode(body []byte) (string, bool) {
	body = []byte(strings.TrimSpace(string(body)))
	if len(body) == 0 {
		return "", false
	}
	var env struct {
		Data struct {
			DebugCode *string `json:"debug_code"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return "", false
	}
	if env.Data.DebugCode == nil {
		return "", false
	}
	code := strings.TrimSpace(*env.Data.DebugCode)
	if code == "" {
		return "", false
	}
	return code, true
}

// ResendOperationID devolve o primeiro resend* listado no passo do funnel.
func (s Step) ResendOperationID() string {
	for _, ref := range s.Operations {
		if strings.HasPrefix(ref.ID, "resend") {
			return ref.ID
		}
	}
	return ""
}

func usageNeedsCode(usage catalog.UsageOperation) bool {
	if len(usage.Body) == 0 {
		return false
	}
	return strings.Contains(string(usage.Body), "${code}")
}

func substHasCode(sub *envsubst.Substitutor) bool {
	if sub == nil {
		return false
	}
	v := sub.String("${code}")
	return v != "" && !strings.Contains(v, "${")
}

// AbsorbDebugCode guarda OTP revelado para o próximo POST com ${code}.
func AbsorbDebugCode(cfg *apitest.Config, body []byte, verbose bool) {
	if cfg == nil {
		return
	}
	code, ok := ParseDebugCode(body)
	if !ok {
		return
	}
	cfg.SetSubstVar("code", code)
	if verbose {
		fmt.Fprintf(os.Stderr, "[simulate] debug_code capturado → ${code}\n")
	}
}

// EnsureOTPCode tenta resend documentado no funnel quando falta ${code}.
func EnsureOTPCode(
	cfg *apitest.Config,
	contract map[string]catalog.Operation,
	usageCat *catalog.UsageCatalog,
	snap *Snapshot,
	verifyOpID string,
	usage catalog.UsageOperation,
	timing *Timing,
	verbose bool,
) (bool, error) {
	if !usageNeedsCode(usage) {
		return substHasCode(&cfg.Substitutor), nil
	}
	if substHasCode(&cfg.Substitutor) {
		return true, nil
	}
	if snap == nil || !snap.HasStep {
		return false, nil
	}
	resendID := snap.Step.ResendOperationID()
	if resendID == "" {
		return false, nil
	}
	resendUsage, has := usageCat.Get(resendID)
	if !has {
		resendUsage = catalog.UsageOperation{ExpectStatus: 200}
	}

	attempts := 1
	if timing != nil {
		attempts = timing.otpAttempts()
	}
	for try := 1; try <= attempts; try++ {
		if verbose && attempts > 1 {
			fmt.Fprintf(os.Stderr, "[simulate] OTP: resend tentativa %d/%d\n", try, attempts)
		}
		res, outcome, err := runResendOnce(cfg, contract, resendID, resendUsage, verbose)
		if err != nil {
			return false, err
		}
		if absorbResendCode(cfg, outcome, verbose) || substHasCode(&cfg.Substitutor) {
			_ = verifyOpID
			return true, nil
		}
		throttled := outcome.Throttled || (res != nil && !res.Passed)
		if throttled && try < attempts {
			waitResendCooldown(resendID, timing, verbose)
			continue
		}
		if res != nil && !res.Passed && !outcome.Throttled {
			return false, fmt.Errorf("%s HTTP %d (sem debug_code?)", resendID, res.GotStatus)
		}
		if try < attempts && (outcome.Throttled || outcome.DebugCode == "") {
			waitResendCooldown(resendID, timing, verbose)
			continue
		}
		break
	}
	if !substHasCode(&cfg.Substitutor) {
		return false, nil
	}
	_ = verifyOpID
	return true, nil
}

// ClearOTPCode remove ${code} para novo resend após verify falho.
func ClearOTPCode(cfg *apitest.Config) {
	if cfg == nil {
		return
	}
	cfg.SetSubstVar("code", "")
}