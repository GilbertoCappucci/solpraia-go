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