package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"

	"github.com/solpraia/solpraia-go/internal/agent"
	"github.com/solpraia/solpraia-go/internal/client"
	"github.com/solpraia/solpraia-go/internal/metrics"
	"github.com/solpraia/solpraia-go/internal/otp"
	"github.com/solpraia/solpraia-go/internal/registry"
)

// Config for onboarding and session maintenance.
type Config struct {
	Password               string
	OTPLogPath             string
	Identity               agent.IdentityConfig
	CollisionRate          float64
	MaxRegisterAttempts    int
	RegisterVerification   string // full, email, skip (from behavior JSON)
}

// HumanPause simulates reading (form=false) or typing in a form (form=true).
type HumanPause func(ctx context.Context, form bool, label string) bool

// Flow completes register/login and verification for one identity.
type Flow struct {
	Client         *client.Client
	Config         Config
	Metrics        *metrics.Collector
	ActiveIdentity agent.Identity
	HumanPause     HumanPause
	// OTP from registerAccount when the API returns data.debug_code (reveal ligado).
	registerEmailDebugCode string
}

type redirectEnvelope struct {
	Data struct {
		Redirect          string `json:"redirect"`
		TwoFactor         bool   `json:"two_factor"`
		PhoneOTPRequired  bool   `json:"phone_otp_required"`
		TokenType         string `json:"token_type"`
		AccessToken       string `json:"access_token"`
		Email             string `json:"email"`
		User              *struct {
			Email string `json:"email"`
		} `json:"user"`
	} `json:"data"`
}

// Bootstrap registers or logs in, then clears verification gates when possible.
func (f *Flow) Bootstrap(ctx context.Context, id agent.Identity, reg *registry.Registry, rng *rand.Rand) error {
	if f.Config.MaxRegisterAttempts < 1 {
		f.Config.MaxRegisterAttempts = 12
	}

	var redirect string
	var err error

	for attempt := 0; attempt < f.Config.MaxRegisterAttempts; attempt++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		plan := PlanRegister(id, f.Config.Identity, reg, rng, f.Config.CollisionRate)
		res, postErr := f.Client.PostJSON("/api/v1/auth/register", plan.Body)
		f.record(res, postErr)
		if postErr != nil {
			return postErr
		}

		switch res.StatusCode {
		case 201, 200:
			redirect, err = parseRedirect(res.Body)
			if err != nil {
				return err
			}
			if code, ok := ParseDebugCode(res.Body); ok {
				f.registerEmailDebugCode = code
			}
			reg.Mark(id)
			return f.finishBootstrap(ctx, id, redirect)
		case 422:
			if plan.Intentional {
				// Expected duplicate of another user — retry with own valid data.
				continue
			}
			if OwnAccountDuplicate(res.Body, id) || looksLikeDuplicate(res.Body) {
				redirect, err = f.login(ctx, id)
				if err != nil {
					return err
				}
				reg.Mark(id)
				return f.finishBootstrap(ctx, id, redirect)
			}
			// Unexpected validation — restart register cycle with valid payload.
			continue
		default:
			return fmt.Errorf("register status %d: %s", res.StatusCode, truncate(string(res.Body), 240))
		}
	}

	return fmt.Errorf("register: exceeded %d attempts for agent %d", f.Config.MaxRegisterAttempts, id.Index)
}

func (f *Flow) finishBootstrap(ctx context.Context, id agent.Identity, redirect string) error {
	f.ActiveIdentity = id
	return f.ContinueFromRedirect(ctx, redirect)
}

// ContinueFromRedirect runs verification gates after register/login (session already set).
func (f *Flow) ContinueFromRedirect(ctx context.Context, redirect string) error {
	_, err := f.resolveGate(ctx, redirect)
	return err
}

// ParseRedirect extracts data.redirect from an API JSON body.
func ParseRedirect(body []byte) (string, error) {
	return parseRedirect(body)
}

func (f *Flow) login(ctx context.Context, id agent.Identity) (string, error) {
	body := map[string]string{
		"email":    id.Email,
		"password": f.Config.Password,
	}
	res, err := f.Client.PostJSON("/api/v1/auth/login", body)
	f.record(res, err)
	if err != nil {
		return "", err
	}
	if res.StatusCode != 200 {
		return "", fmt.Errorf("login status %d: %s", res.StatusCode, truncate(string(res.Body), 240))
	}
	return parseRedirect(res.Body)
}

// IssueBearer exchanges password for a PAT and sets it on the client.
func (f *Flow) IssueBearer(id agent.Identity) (string, error) {
	body := map[string]string{
		"email":       id.Email,
		"password":    f.Config.Password,
		"device_name": fmt.Sprintf("solpraia-load-agent-%d", id.Index),
	}
	res, err := f.Client.PostJSON("/api/v1/auth/token", body)
	f.record(res, err)
	if err != nil {
		return "", err
	}
	if res.StatusCode != 200 {
		return "", fmt.Errorf("issueAuthToken status %d: %s", res.StatusCode, truncate(string(res.Body), 240))
	}

	var env redirectEnvelope
	if err := json.Unmarshal(res.Body, &env); err != nil {
		return "", err
	}
	if env.Data.TwoFactor || env.Data.PhoneOTPRequired {
		return "", fmt.Errorf("issueAuthToken blocked: redirect=%s (complete session gates first)", env.Data.Redirect)
	}
	token := strings.TrimSpace(env.Data.AccessToken)
	if token == "" {
		return "", fmt.Errorf("issueAuthToken: empty access_token (redirect=%s)", env.Data.Redirect)
	}
	f.Client.SetBearer(token)
	return token, nil
}

// GetMe calls getAuthMe and returns email when OK.
func (f *Flow) GetMe() (string, error) {
	res, err := f.Client.Get("/api/v1/auth/me")
	f.record(res, err)
	if err != nil {
		return "", err
	}
	if res.StatusCode == 401 {
		return "", fmt.Errorf("getAuthMe: unauthorized")
	}
	if res.StatusCode != 200 {
		return "", fmt.Errorf("getAuthMe status %d: %s", res.StatusCode, truncate(string(res.Body), 200))
	}

	var env struct {
		Data struct {
			Email string `json:"email"`
		} `json:"data"`
	}
	if err := json.Unmarshal(res.Body, &env); err != nil {
		return "", err
	}
	if env.Data.Email == "" {
		return "", fmt.Errorf("getAuthMe: missing email")
	}
	return env.Data.Email, nil
}

func (f *Flow) resolveGate(ctx context.Context, redirect string) (string, error) {
	redirect = strings.TrimSpace(redirect)
	for steps := 0; steps < 8; steps++ {
		switch {
		case redirect == "" || redirect == "/app":
			return "", nil
		case redirect == "/email/verify":
			next, err := f.verifyEmail(ctx)
			if err != nil {
				return "", err
			}
			if strings.EqualFold(f.Config.RegisterVerification, "email") {
				return "", nil
			}
			redirect = next
		case redirect == "/phone/verify":
			next, err := f.verifyPhone(ctx)
			if err != nil {
				return "", err
			}
			if strings.EqualFold(f.Config.RegisterVerification, "phone") {
				return "", nil
			}
			redirect = next
		case redirect == "/login/phone-otp":
			next, err := f.completeLoginPhoneOTP(ctx)
			if err != nil {
				return "", err
			}
			redirect = next
		case redirect == "/two-factor-challenge":
			return "", fmt.Errorf("two-factor required for %s — disable 2FA on load accounts or add TOTP support", redirect)
		default:
			// Gate already passed or unknown shell path; try me.
			if _, err := f.GetMe(); err == nil {
				return "", nil
			}
			return "", fmt.Errorf("unhandled auth redirect %q", redirect)
		}
	}
	return "", fmt.Errorf("too many verification steps (last redirect %q)", redirect)
}

func (f *Flow) verifyEmail(ctx context.Context) (string, error) {
	if f.HumanPause != nil && !f.HumanPause(ctx, false, "abrindo verificação de e-mail") {
		return "", ctx.Err()
	}
	shell, shellErr := f.Client.Get("/email/verify")
	f.record(shell, shellErr)

	if f.HumanPause != nil && !f.HumanPause(ctx, false, "solicitando código por e-mail") {
		return "", ctx.Err()
	}
	code := f.registerEmailDebugCode
	f.registerEmailDebugCode = ""

	if code == "" {
		offset := otp.FileOffset(f.Config.OTPLogPath)
		resend, _ := f.Client.PostJSON("/api/v1/auth/email-verification/resend", map[string]any{})
		f.record(resend, nil)
		if c, ok := ParseDebugCode(resend.Body); ok {
			code = c
		}
		if code == "" {
			if f.HumanPause != nil && !f.HumanPause(ctx, false, "lendo o e-mail e anotando o código") {
				return "", ctx.Err()
			}
			var err error
			code, err = otp.WaitFromLog(ctx, f.Config.OTPLogPath, otp.WaitOptions{
				SinceOffset: offset,
				Email:       f.ActiveIdentity.Email,
				Kind:        otp.KindEmailMail,
			}, 0)
			if err != nil {
				return "", fmt.Errorf("email OTP: %w", err)
			}
		}
	}

	if f.HumanPause != nil && !f.HumanPause(ctx, true, "digitando código de e-mail") {
		return "", ctx.Err()
	}

	res, err := f.Client.PostJSON("/api/v1/auth/email-verification/verify", map[string]string{"code": code})
	f.record(res, err)
	if err != nil {
		return "", err
	}
	if res.StatusCode != 200 {
		return "", fmt.Errorf("verifyEmail status %d: %s", res.StatusCode, truncate(string(res.Body), 200))
	}
	redirect, err := parseRedirect(res.Body)
	if err != nil {
		return "", err
	}
	if phoneCode, ok := ParseDebugCode(res.Body); ok {
		f.registerEmailDebugCode = phoneCode // reuse slot for next phone gate (SMS após verify e-mail)
	}
	return redirect, nil
}

func (f *Flow) verifyPhone(ctx context.Context) (string, error) {
	// SMS is often queued right after email verify (before resend); offset must include that window.
	offset := otp.FileOffset(f.Config.OTPLogPath)

	if f.HumanPause != nil && !f.HumanPause(ctx, false, "abrindo verificação de telefone") {
		return "", ctx.Err()
	}
	shell, shellErr := f.Client.Get("/phone/verify")
	f.record(shell, shellErr)

	if f.HumanPause != nil && !f.HumanPause(ctx, false, "solicitando código por SMS") {
		return "", ctx.Err()
	}
	code := f.registerEmailDebugCode
	f.registerEmailDebugCode = ""

	if code == "" {
		resend, _ := f.Client.PostJSON("/api/v1/auth/phone-verification/resend", map[string]any{})
		f.record(resend, nil)
		if c, ok := ParseDebugCode(resend.Body); ok {
			code = c
		}
	}
	if code == "" {
		if f.HumanPause != nil && !f.HumanPause(ctx, false, "lendo a mensagem SMS") {
			return "", ctx.Err()
		}
		var err error
		code, err = otp.WaitFromLog(ctx, f.Config.OTPLogPath, otp.WaitOptions{
			SinceOffset: offset,
			Phone:       f.ActiveIdentity.Phone,
			Kind:        otp.KindSMS,
		}, 0)
		if err != nil {
			return "", fmt.Errorf("phone OTP: %w", err)
		}
	}

	if f.HumanPause != nil && !f.HumanPause(ctx, true, "digitando código SMS") {
		return "", ctx.Err()
	}

	res, err := f.Client.PostJSON("/api/v1/auth/phone-verification/verify", map[string]string{"code": code})
	f.record(res, err)
	if err != nil {
		return "", err
	}
	if res.StatusCode != 200 {
		return "", fmt.Errorf("verifyPhone status %d: %s", res.StatusCode, truncate(string(res.Body), 200))
	}
	return parseRedirect(res.Body)
}

func (f *Flow) completeLoginPhoneOTP(ctx context.Context) (string, error) {
	offset := otp.FileOffset(f.Config.OTPLogPath)

	if f.HumanPause != nil && !f.HumanPause(ctx, false, "abrindo desafio SMS do login") {
		return "", ctx.Err()
	}
	shell, shellErr := f.Client.Get("/login/phone-otp")
	f.record(shell, shellErr)

	if f.HumanPause != nil && !f.HumanPause(ctx, false, "solicitando código SMS") {
		return "", ctx.Err()
	}
	resend, _ := f.Client.PostJSON("/api/v1/auth/login-phone-otp-challenge/resend", map[string]any{})
	f.record(resend, nil)
	code, ok := ParseDebugCode(resend.Body)
	if !ok {
		if f.HumanPause != nil && !f.HumanPause(ctx, false, "lendo a mensagem SMS") {
			return "", ctx.Err()
		}
		var err error
		code, err = otp.WaitFromLog(ctx, f.Config.OTPLogPath, otp.WaitOptions{
			SinceOffset: offset,
			Phone:       f.ActiveIdentity.Phone,
			Kind:        otp.KindSMS,
		}, 0)
		if err != nil {
			return "", fmt.Errorf("login phone OTP: %w", err)
		}
	}

	if f.HumanPause != nil && !f.HumanPause(ctx, true, "digitando código SMS") {
		return "", ctx.Err()
	}

	res, err := f.Client.PostJSON("/api/v1/auth/login-phone-otp-challenge", map[string]string{"code": code})
	f.record(res, err)
	if err != nil {
		return "", err
	}
	if res.StatusCode != 200 {
		return "", fmt.Errorf("loginPhoneOtp status %d: %s", res.StatusCode, truncate(string(res.Body), 200))
	}
	return parseRedirect(res.Body)
}

func (f *Flow) record(res client.Result, err error) {
	if f.Metrics == nil {
		return
	}
	failed := err != nil || res.StatusCode >= 400
	code := res.StatusCode
	f.Metrics.Record(code, res.Latency, failed)
}

func parseRedirect(body []byte) (string, error) {
	var env redirectEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return "", err
	}
	return env.Data.Redirect, nil
}

func looksLikeDuplicate(body []byte) bool {
	s := strings.ToLower(string(body))
	return strings.Contains(s, "already been taken") ||
		strings.Contains(s, "has already been taken") ||
		strings.Contains(s, "já está em uso") ||
		strings.Contains(s, "já foi")
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}