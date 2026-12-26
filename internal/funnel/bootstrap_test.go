package funnel

import "testing"

func TestParseBootstrap(t *testing.T) {
	raw := []byte(`{
		"data": {
			"auth_state": "authenticated",
			"next_action": "verify_email",
			"redirect": "/email/verify",
			"registration_enabled": true
		}
	}`)
	b, err := ParseBootstrap(raw)
	if err != nil {
		t.Fatal(err)
	}
	if b.NextAction != "verify_email" || b.Redirect != "/email/verify" {
		t.Fatalf("unexpected %+v", b)
	}
}

func TestParseBootstrapBillingPlanSelection(t *testing.T) {
	raw := []byte(`{
		"data": {
			"auth_state": "authenticated",
			"next_action": "plan_selection",
			"redirect": "/plan-selection",
			"registration_enabled": true,
			"billing": {
				"step": "plan_selection",
				"read": {
					"operation_id": "listPlanSelectionOptions",
					"method": "GET",
					"path": "/api/v1/billing/plan-selection"
				},
				"write": {
					"operation_id": "stagePlanSelection",
					"method": "POST",
					"path": "/api/v1/billing/plan-selection"
				}
			}
		}
	}`)
	b, err := ParseBootstrap(raw)
	if err != nil {
		t.Fatal(err)
	}
	if b.Billing == nil || b.Billing.Read == nil || b.Billing.Write == nil {
		t.Fatalf("billing missing: %+v", b.Billing)
	}
	if b.Billing.Read.OperationID != "listPlanSelectionOptions" {
		t.Fatalf("read %q", b.Billing.Read.OperationID)
	}
	if b.Billing.Write.OperationID != "stagePlanSelection" {
		t.Fatalf("write %q", b.Billing.Write.OperationID)
	}
}

func TestParseDebugCode(t *testing.T) {
	raw := []byte(`{"data":{"redirect":"/x","debug_code":"042819"}}`)
	code, ok := ParseDebugCode(raw)
	if !ok || code != "042819" {
		t.Fatalf("got %q ok=%v", code, ok)
	}
}

func TestStepFor(t *testing.T) {
	c := &Catalog{
		BootstrapOperation: "resolveAuthBootstrap",
		NextAction: map[string]Step{
			"app": {Terminal: true},
		},
	}
	s, ok := c.StepFor("app")
	if !ok || !s.Terminal {
		t.Fatalf("step app: ok=%v %+v", ok, s)
	}
}