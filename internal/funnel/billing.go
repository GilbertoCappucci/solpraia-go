package funnel

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/GilbertoCappucci/solpraia-go/internal/apitest"
	"github.com/GilbertoCappucci/solpraia-go/internal/catalog"
)

// BillingCommandRef espelha data.billing.read|write do resolveAuthBootstrap.
type BillingCommandRef struct {
	OperationID string `json:"operation_id"`
	Method      string `json:"method"`
	Path        string `json:"path"`
}

// Billing onboarding de assinatura no bootstrap (solpraia-rust billing_bootstrap.rs).
type Billing struct {
	Step     string             `json:"step"`
	Read     *BillingCommandRef `json:"read"`
	Write    *BillingCommandRef `json:"write"`
	Checkout *BillingCheckout   `json:"checkout"`
}

// BillingCheckout resumo em plan_payment (confirmPlanPayment).
type BillingCheckout struct {
	PlanPaymentID   int64  `json:"plan_payment_id"`
	PlanName        string `json:"plan_name"`
	AmountFormatted string `json:"amount_formatted"`
	PaymentSimulate bool   `json:"payment_simulate"`
}

// WriteOperationID prioriza data.billing.write sobre funnel.json auto_run.
func WriteOperationID(snap *Snapshot) string {
	if snap == nil || snap.Bootstrap == nil {
		return ""
	}
	if snap.Bootstrap.Billing == nil || snap.Bootstrap.Billing.Write == nil {
		return ""
	}
	return strings.TrimSpace(snap.Bootstrap.Billing.Write.OperationID)
}

// ApplyBillingCheckoutVars define ${plan_payment_id} quando o bootstrap traz checkout.
func ApplyBillingCheckoutVars(cfg *apitest.Config, b *Billing) {
	if cfg == nil || b == nil || b.Checkout == nil || b.Checkout.PlanPaymentID <= 0 {
		return
	}
	cfg.SetSubstVar("plan_payment_id", strconv.FormatInt(b.Checkout.PlanPaymentID, 10))
}

// runBootstrapBillingRead executa GET list* quando o orchestrator indicar read.operation_id.
func runBootstrapBillingRead(
	cfg *apitest.Config,
	contract map[string]catalog.Operation,
	usageCat *catalog.UsageCatalog,
	snap *Snapshot,
	verbose bool,
) error {
	if cfg == nil || snap == nil || snap.Bootstrap == nil || snap.Bootstrap.Billing == nil {
		return nil
	}
	ref := snap.Bootstrap.Billing.Read
	if ref == nil {
		ApplyBillingCheckoutVars(cfg, snap.Bootstrap.Billing)
		return nil
	}
	ApplyBillingCheckoutVars(cfg, snap.Bootstrap.Billing)
	readID := strings.TrimSpace(ref.OperationID)
	if readID == "" {
		return nil
	}
	op, ok := contract[readID]
	if !ok {
		return fmt.Errorf("bootstrap billing.read %q não está no contrato (catalog.md)", readID)
	}
	usage, has := usageCat.Get(readID)
	if !has {
		usage = catalog.UsageOperation{ExpectStatus: 200}
	}
	if verbose {
		fmt.Printf("  billing.read: %s %s\n", ref.Method, readID)
	}
	res, err := apitest.RunOne(*cfg, op, usage)
	if err != nil {
		return err
	}
	apitest.PrintHuman(res)
	if !res.Passed {
		return fmt.Errorf("%s HTTP %d", readID, res.GotStatus)
	}
	AbsorbBillingListVars(cfg, readID, res.ResponseBody, verbose)
	ApplyBillingCheckoutVars(cfg, snap.Bootstrap.Billing)
	return nil
}

// AbsorbBillingListVars preenche ${plan_id} ou ${provider_payment_id} a partir de listagens.
func AbsorbBillingListVars(cfg *apitest.Config, listOpID string, body []byte, verbose bool) {
	if cfg == nil || len(body) == 0 {
		return
	}
	body = []byte(strings.TrimSpace(string(body)))
	switch listOpID {
	case "listPlanSelectionOptions":
		absorbFirstInt64InArray(cfg, body, "plans", "id", "plan_id", verbose)
	case "listPlanPaymentMethods":
		absorbFirstInt64InArray(cfg, body, "providers", "id", "provider_payment_id", verbose)
	}
}

func absorbFirstInt64InArray(cfg *apitest.Config, body []byte, arrayKey, idKey, varName string, verbose bool) {
	var env struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil || env.Data == nil {
		return
	}
	raw, ok := env.Data[arrayKey]
	if !ok || len(raw) == 0 {
		return
	}
	var items []map[string]any
	if err := json.Unmarshal(raw, &items); err != nil || len(items) == 0 {
		return
	}
	idVal, ok := items[0][idKey]
	if !ok {
		return
	}
	var id int64
	switch v := idVal.(type) {
	case float64:
		id = int64(v)
	case json.Number:
		n, _ := v.Int64()
		id = n
	default:
		return
	}
	if id <= 0 {
		return
	}
	cfg.SetSubstVar(varName, strconv.FormatInt(id, 10))
	if verbose {
		fmt.Printf("[simulate] %s[0].%s → ${%s}\n", arrayKey, idKey, varName)
	}
}