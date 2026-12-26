package funnel

import "testing"

func TestParseResendOutcomeThrottled(t *testing.T) {
	body := []byte(`{"data":{"redirect":"/email/verify","status":"email-otp-throttled"}}`)
	out := ParseResendOutcome(body)
	if !out.Throttled {
		t.Fatalf("expected throttled, got %+v", out)
	}
	if out.DebugCode != "" {
		t.Fatalf("unexpected code: %q", out.DebugCode)
	}
}

func TestParseResendOutcomeSent(t *testing.T) {
	body := []byte(`{"data":{"status":"email-otp-sent","debug_code":"123456"}}`)
	out := ParseResendOutcome(body)
	if out.Throttled {
		t.Fatal("not throttled")
	}
	if out.DebugCode != "123456" {
		t.Fatalf("code %q", out.DebugCode)
	}
}