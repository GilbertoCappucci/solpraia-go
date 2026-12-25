package otp

import (
	"strings"
	"testing"
)

const sampleTwoAgents = `
[queue] INFO laravel::mail: Mail logged id=1 from="hello@example.com" to=admin1@solpraia.com.br subject="Verify" text=
[queue] DEBUG laravel::mail: Mail logged HTML id=1 html="<span>1 2 3 4 5 6</span>" "Mail logged HTML"
[queue] INFO laravel::mail: Mail logged id=2 from="hello@example.com" to=admin2@solpraia.com.br subject="Verify" text=
[queue] DEBUG laravel::mail: Mail logged HTML id=2 html="<span>9 8 7 6 5 4</span>" "Mail logged HTML"
`

func TestFindCodeForEmail(t *testing.T) {
	opts := WaitOptions{Email: "admin2@solpraia.com.br", Kind: KindEmailMail}
	got := findCodeInChunk(sampleTwoAgents, opts)
	if got != "987654" {
		t.Fatalf("admin2 code: got %q want 987654", got)
	}
	opts.Email = "admin1@solpraia.com.br"
	got = findCodeInChunk(sampleTwoAgents, opts)
	if got != "123456" {
		t.Fatalf("admin1 code: got %q want 123456", got)
	}
}

func TestSMSBeforeResendStillInChunk(t *testing.T) {
	// SMS enfileirado ao concluir e-mail; offset no início do passo phone (antes do resend) deve enxergar.
	chunk := `[queue] INFO laravel::sms: SMS logged to=+5511123456789
[queue] DEBUG laravel::sms: SMS logged text text="code is 445926."
[server] POST /api/v1/auth/phone-verification/resend`
	opts := WaitOptions{SinceOffset: 0, Phone: "+5511123456789", Kind: KindSMS}
	got := findCodeInChunk(chunk, opts)
	if got != "445926" {
		t.Fatalf("got %q", got)
	}
}

func TestFindCodeSMS(t *testing.T) {
	chunk := `[queue] INFO laravel::sms: SMS logged id=a from=x to=+55111123456789 "SMS logged"
[queue] DEBUG laravel::sms: SMS logged text id=a text="Your SolPraia verification code is 442211."`
	opts := WaitOptions{Phone: "+55111123456789", Kind: KindSMS}
	got := findCodeInChunk(chunk, opts)
	if got != "442211" {
		t.Fatalf("got %q want 442211", got)
	}
}

func TestRustDevLogSpacedCodeInText(t *testing.T) {
	line := `[queue] 2026-12-25T08:23:40.249532Z  INFO job: laravel::mail: Mail logged to="admin1@solpraia.com.br" text="SolPraia\n\nVerifique\n\n7 3 5 8 1 3\n\nSolPraia" attachments=0`
	opts := WaitOptions{Email: "admin1@solpraia.com.br", Kind: KindEmailMail}
	got := findCodeInChunk(line, opts)
	if got != "735813" {
		t.Fatalf("got %q want 735813", got)
	}
}

func TestWelcomeMailWithoutCodeSkipped(t *testing.T) {
	welcome := `[queue] INFO laravel::mail: Mail logged to="Admin1 <admin1@solpraia.com.br>" subject="Bem-vindo" text="Olá sem código OTP aqui" attachments=0`
	verify := `[queue] INFO laravel::mail: Mail logged to="admin1@solpraia.com.br" subject="Verifique" text="código\n\n1 2 3 4 5 6\n" attachments=0`
	opts := WaitOptions{Email: "admin1@solpraia.com.br", Kind: KindEmailMail}
	got := findCodeInChunk(welcome+"\n"+verify, opts)
	if got != "123456" {
		t.Fatalf("got %q want 123456", got)
	}
}

func TestSinceOffsetIsolatesChunk(t *testing.T) {
	full := "noise 111111\n" + sampleTwoAgents
	// Simulate reading only tail after first mail block starts at admin2.
	idx := strings.Index(full, "Mail logged id=2")
	if idx < 0 {
		t.Fatal("fixture")
	}
	tail := full[idx:]
	opts := WaitOptions{Email: "admin2@solpraia.com.br", Kind: KindEmailMail}
	got := findCodeInChunk(tail, opts)
	if got != "987654" {
		t.Fatalf("got %q", got)
	}
}