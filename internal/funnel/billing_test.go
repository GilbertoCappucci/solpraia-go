package funnel

import (
	"testing"

	"github.com/GilbertoCappucci/solpraia-go/internal/apitest"
	"github.com/GilbertoCappucci/solpraia-go/internal/envsubst"
)

func TestApplyBillingCheckoutVars(t *testing.T) {
	cfg := &apitest.Config{Substitutor: envsubst.Substitutor{Vars: map[string]string{}}}
	ApplyBillingCheckoutVars(cfg, &Billing{
		Checkout: &BillingCheckout{PlanPaymentID: 42, PaymentSimulate: true},
	})
	if cfg.Substitutor.String("${plan_payment_id}") != "42" {
		t.Fatalf("plan_payment_id: %q", cfg.Substitutor.String("${plan_payment_id}"))
	}
	ApplyBillingCheckoutVars(cfg, nil)
	ApplyBillingCheckoutVars(cfg, &Billing{Checkout: &BillingCheckout{PlanPaymentID: 0}})
}

func TestAbsorbBillingListVarsPlanID(t *testing.T) {
	cfg := &apitest.Config{Substitutor: envsubst.Substitutor{Vars: map[string]string{}}}
	body := []byte(`{"data":{"plans":[{"id":3,"name":"Pro"}],"billing_discounts":[]}}`)
	AbsorbBillingListVars(cfg, "listPlanSelectionOptions", body, false)
	if cfg.Substitutor.String("${plan_id}") != "3" {
		t.Fatalf("plan_id: %q", cfg.Substitutor.String("${plan_id}"))
	}
}