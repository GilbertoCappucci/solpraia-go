package funnel

import "time"

// Timing pausas e tolerância OTP do simulador humano (nil = sem pausas extras; OTP com 1 resend).
type Timing struct {
	StepThinkMS func() int

	OTPRetryMax             int
	ResendCooldownRespect   bool
	ResendCooldownEmailSec  int
	ResendCooldownPhoneSec  int
}

func (t *Timing) sleepStepThink(label string) {
	if t == nil || t.StepThinkMS == nil {
		return
	}
	ms := t.StepThinkMS()
	if ms <= 0 {
		return
	}
	Pause(label, time.Duration(ms)*time.Millisecond)
}

func (t *Timing) otpAttempts() int {
	if t == nil || t.OTPRetryMax < 1 {
		return 1
	}
	return t.OTPRetryMax
}

func (t *Timing) cooldownSecForResend(resendOpID string) int {
	sec := 10
	if t == nil {
		return sec
	}
	if isPhoneResend(resendOpID) {
		if t.ResendCooldownPhoneSec > 0 {
			return t.ResendCooldownPhoneSec
		}
		return sec
	}
	if t.ResendCooldownEmailSec > 0 {
		return t.ResendCooldownEmailSec
	}
	return sec
}

func isPhoneResend(opID string) bool {
	switch opID {
	case "resendPhoneVerification", "resendLoginPhoneOtpChallenge":
		return true
	default:
		return false
	}
}